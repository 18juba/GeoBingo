export function useContagem(fim: Date) {
  const restante = ref('')
  let timer: ReturnType<typeof setInterval> | undefined

  function atualizar() {
    const ms = fim.getTime() - Date.now()
    if (ms <= 0) {
      restante.value = 'encerrada'
      return
    }
    const totalMin = Math.floor(ms / 60_000)
    restante.value = `${Math.floor(totalMin / 60)}h ${totalMin % 60}min`
  }


  onMounted(() => {
    atualizar()
    timer = setInterval(atualizar, 30_000)
  })

  onUnmounted(() => clearInterval(timer))

  return { restante }
}