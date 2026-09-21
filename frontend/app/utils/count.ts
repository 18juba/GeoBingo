/**
 * Composable = o "custom hook" do Vue.
 * Ficando em app/composables/, o Nuxt importa automaticamente: basta chamar
 * useContagem(...) em qualquer página ou componente.
 */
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

  // Equivale ao "return () => clearInterval(...)" de um useEffect
  onUnmounted(() => clearInterval(timer))

  return { restante }
}