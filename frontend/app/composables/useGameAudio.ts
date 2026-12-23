const sounds = {
  switch: 'tab_switch',
  accept: 'accept',
  back: 'back',
  volume: 'slider_tick',
  correct: 'achievement',
  wrong: 'invalid',
  hint: 'tooltip',
  fact: 'blip_up',
  win: 'quest_complete',
  loss: 'blip_down',
} as const

type SoundCue = keyof typeof sounds

const cueVolumes: Partial<Record<SoundCue, number>> = {
  correct: 0.65,
  wrong: 0.65,
}

const clips = new Map<SoundCue, HTMLAudioElement>()

export function useGameAudio() {
  const { settings } = useGameSettings()

  function play(cue: SoundCue, gain = 1) {
    if (!import.meta.client || !Number.isFinite(settings.value.effects) || settings.value.effects <= 0) return
    const volumeScale = cueVolumes[cue] ?? 1
    const volume = Math.max(0, Math.min(1, (settings.value.effects / 100) * volumeScale * gain))
    if (!Number.isFinite(volume) || volume <= 0) return
    let clip = clips.get(cue)
    if (!clip) {
      clip = new Audio(`/audio/ui/ui_${sounds[cue]}.ogg`)
      clips.set(cue, clip)
    }
    clip.volume = volume
    clip.currentTime = 0
    void clip.play().catch(() => {})
  }

  return { play }
}
