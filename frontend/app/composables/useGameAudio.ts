const sounds = {
  select: 'place',
  switch: 'tab_switch',
  accept: 'accept',
  back: 'back',
  open: 'popup_in',
  close: 'popup_out',
  volume: 'slider_tick',
  correct: 'achievement',
  wrong: 'invalid',
  hint: 'tooltip',
  fact: 'blip_up',
  win: 'quest_complete',
  loss: 'blip_down',
} as const

type SoundCue = keyof typeof sounds
const clips = new Map<SoundCue, HTMLAudioElement>()

export function useGameAudio() {
  const { settings } = useGameSettings()

  function play(cue: SoundCue) {
    if (!import.meta.client || !Number.isFinite(settings.value.effects) || settings.value.effects <= 0) return
    let clip = clips.get(cue)
    if (!clip) {
      clip = new Audio(`/audio/ui/ui_${sounds[cue]}.ogg`)
      clips.set(cue, clip)
    }
    clip.volume = Math.min(1, settings.value.effects / 100)
    clip.currentTime = 0
    void clip.play().catch(() => {})
  }

  return { play }
}
