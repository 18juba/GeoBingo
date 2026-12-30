const REMINDER_LOCAL_HOUR = 19

/** Browser notification once a day, only for who has not played yet. */
export function useDailyReminder() {
  const api = useGameApi()
  const { track } = useFunnelMetrics()
  const available = ref(false)
  const enabled = ref(false)
  const pending = ref(false)
  const failure = ref('')
  let publicKey = ''

  async function load() {
    if (!('serviceWorker' in navigator) || !('PushManager' in window) || !('Notification' in window)) return
    try {
      publicKey = (await api.reminderKey()).publicKey
      const registration = await navigator.serviceWorker.getRegistration()
      if (!registration) return
      available.value = true
      enabled.value = Notification.permission === 'granted' && Boolean(await registration.pushManager.getSubscription())
    } catch { /* Without a key on the server there is no reminder to offer. */ }
  }

  async function enable() {
    if (await Notification.requestPermission() !== 'granted') {
      failure.value = 'Permita as notificações no navegador para receber o lembrete.'
      return
    }
    const registration = await navigator.serviceWorker.ready
    const subscription = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: publicKey })
    const hour = new Date()
    hour.setHours(REMINDER_LOCAL_HOUR, 0, 0, 0)
    try {
      await api.saveReminder(subscription.endpoint, hour.getUTCHours())
    } catch (error) {
      await subscription.unsubscribe()
      throw error
    }
    enabled.value = true
    track('reminder_enabled')
  }

  async function disable() {
    await api.cancelReminder()
    enabled.value = false
    const registration = await navigator.serviceWorker.getRegistration()
    const subscription = await registration?.pushManager.getSubscription()
    await subscription?.unsubscribe()
  }

  async function toggle(value: boolean) {
    if (pending.value) return
    pending.value = true
    failure.value = ''
    try { await (value ? enable() : disable()) }
    catch { failure.value = 'Não foi possível alterar o lembrete agora.' }
    finally { pending.value = false }
  }

  onMounted(load)
  return { available, enabled, pending, failure, toggle }
}
