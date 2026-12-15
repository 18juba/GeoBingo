type SoundCue = 'select' | 'correct' | 'wrong' | 'hint' | 'fact' | 'win' | 'loss'

let sharedContext: AudioContext | null = null

function audioContext(): AudioContext | null {
  if (!import.meta.client) return null
  const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!Ctor) return null
  if (!sharedContext) {
    try {
      sharedContext = new Ctor()
    } catch {
      return null
    }
  }
  if (sharedContext.state === 'suspended') {
    void sharedContext.resume().catch(() => {})
  }
  return sharedContext
}

function scheduleTone(
  ctx: AudioContext,
  freq: number,
  startOffset: number,
  duration: number,
  volume: number,
  type: OscillatorType = 'square',
) {
  const start = ctx.currentTime + startOffset
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  osc.type = type
  osc.frequency.setValueAtTime(freq, start)
  gain.gain.setValueAtTime(0.0001, start)
  gain.gain.linearRampToValueAtTime(volume, start + 0.01)
  gain.gain.exponentialRampToValueAtTime(0.0001, start + duration)
  osc.connect(gain)
  gain.connect(ctx.destination)
  osc.start(start)
  osc.stop(start + duration + 0.02)
}

export function useGameAudio() {
  const { settings } = useGameSettings()

  function play(cue: SoundCue) {
    if (!import.meta.client) return
    const level = settings.value.effects
    if (!Number.isFinite(level) || level <= 0) return
    const ctx = audioContext()
    if (!ctx) return
    const vol = Math.max(0.004, Math.min(0.09, (level / 100) * 0.07))

    switch (cue) {
      case 'select':
        scheduleTone(ctx, 440, 0, 0.045, vol * 0.7, 'triangle')
        break
      case 'hint':
        scheduleTone(ctx, 392, 0, 0.06, vol * 0.7, 'triangle')
        scheduleTone(ctx, 523.25, 0.055, 0.08, vol * 0.7, 'triangle')
        break
      case 'correct':
        scheduleTone(ctx, 523.25, 0, 0.075, vol, 'square')
        scheduleTone(ctx, 783.99, 0.07, 0.12, vol, 'square')
        break
      case 'wrong':
        scheduleTone(ctx, 220, 0, 0.085, vol * 0.85, 'sawtooth')
        scheduleTone(ctx, 164.81, 0.08, 0.13, vol * 0.85, 'sawtooth')
        break
      case 'fact':
        scheduleTone(ctx, 523.25, 0, 0.06, vol * 0.65, 'triangle')
        scheduleTone(ctx, 659.25, 0.055, 0.06, vol * 0.65, 'triangle')
        scheduleTone(ctx, 783.99, 0.11, 0.1, vol * 0.65, 'triangle')
        break
      case 'win':
        scheduleTone(ctx, 523.25, 0, 0.09, vol, 'square')
        scheduleTone(ctx, 659.25, 0.085, 0.09, vol, 'square')
        scheduleTone(ctx, 783.99, 0.17, 0.09, vol, 'square')
        scheduleTone(ctx, 1046.5, 0.26, 0.22, vol, 'square')
        break
      case 'loss':
        scheduleTone(ctx, 392, 0, 0.1, vol * 0.8, 'triangle')
        scheduleTone(ctx, 329.63, 0.1, 0.1, vol * 0.8, 'triangle')
        scheduleTone(ctx, 261.63, 0.2, 0.18, vol * 0.8, 'triangle')
        break
    }
  }

  return { play }
}
