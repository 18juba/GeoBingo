import edsonSheet from '~/assets/assistants/edson.png'
import guilhermeSheet from '~/assets/assistants/guilherme.png'
import { isLocalBoardImage, optionImageCandidates } from '~/utils/game-display'
import type { FlagStyle } from '~/utils/game-display'
import { displayShareHost } from '~/utils/share'
import type { ShareCardAnswer, ShareCardData } from '~/utils/share'

const CARD_W = 1200
const CARD_H = 630

// Match theme tokens from app/assets/css/main.css.
const PALETTE = {
  bgDeep: '#080912',
  surface: '#16172a',
  surfaceElevated: '#202237',
  borderPanel: '#494e6e',
  borderStrong: '#5c6387',
  ink: '#f7f7fb',
  inkSoft: '#dde0ea',
  inkMuted: '#bcbcca',
  inkSubtle: '#9da6b9',
  primary: '#78ab59',
  accent: '#82c6d2',
  accentBg: '#273344',
  accentSoft: '#a6e7f3',
  successBg: '#29443d',
  successBorder: '#a0cb87',
  successInk: '#c5f1b4',
  dangerBg: '#512832',
  dangerBorder: '#f29999',
  dangerInk: '#ffc7c7',
  warningBg: '#3a311c',
  warningBorder: '#e0b84c',
  warningInk: '#f6de8a',
} as const

function loadImage(src: string, crossOrigin?: 'anonymous', timeoutMs = 2500): Promise<HTMLImageElement | null> {
  return new Promise(resolve => {
    const img = new Image()
    if (crossOrigin) img.crossOrigin = crossOrigin
    const timer = setTimeout(() => resolve(null), timeoutMs)
    img.onload = () => {
      clearTimeout(timer)
      resolve(img)
    }
    img.onerror = () => {
      clearTimeout(timer)
      resolve(null)
    }
    img.src = src
  })
}

async function loadAnswerImage(answer: ShareCardAnswer, flagStyle: FlagStyle): Promise<{ img: HTMLImageElement; local: boolean } | null> {
  for (const src of optionImageCandidates(answer, flagStyle)) {
    const local = isLocalBoardImage(src)
    const img = await loadImage(src, local ? undefined : 'anonymous', local ? 2000 : 1500)
    if (img && img.naturalWidth > 0) {
      return { img, local }
    }
  }
  return null
}

function drawRoundedRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.lineTo(x + w - radius, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + radius)
  ctx.lineTo(x + w, y + h - radius)
  ctx.quadraticCurveTo(x + w, y + h, x + w - radius, y + h)
  ctx.lineTo(x + radius, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - radius)
  ctx.lineTo(x, y + radius)
  ctx.quadraticCurveTo(x, y, x + radius, y)
  ctx.closePath()
}

function drawCoverImage(
  ctx: CanvasRenderingContext2D,
  img: HTMLImageElement,
  dx: number,
  dy: number,
  dw: number,
  dh: number,
) {
  const scale = Math.max(dw / img.naturalWidth, dh / img.naturalHeight)
  const sw = dw / scale
  const sh = dh / scale
  const sx = (img.naturalWidth - sw) / 2
  const sy = (img.naturalHeight - sh) / 2
  ctx.drawImage(img, sx, sy, sw, sh, dx, dy, dw, dh)
}

function truncateText(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string {
  if (ctx.measureText(text).width <= maxWidth) return text
  let out = text
  while (out.length > 1 && ctx.measureText(`${out}…`).width > maxWidth) {
    out = out.slice(0, -1)
  }
  return `${out.trimEnd()}…`
}

function wrapTwoLines(ctx: CanvasRenderingContext2D, text: string, maxWidth: number): string[] {
  if (ctx.measureText(text).width <= maxWidth) return [text]
  const words = text.split(/\s+/).filter(Boolean)
  if (words.length <= 1) return [truncateText(ctx, text, maxWidth)]
  let first = ''
  let splitIndex = 0
  for (let i = 0; i < words.length; i++) {
    const candidate = first ? `${first} ${words[i]}` : words[i]!
    if (ctx.measureText(candidate).width <= maxWidth || !first) {
      first = candidate
      splitIndex = i + 1
    } else {
      break
    }
  }
  const rest = words.slice(splitIndex).join(' ')
  if (!rest) return [truncateText(ctx, first, maxWidth)]
  return [truncateText(ctx, first, maxWidth), truncateText(ctx, rest, maxWidth)]
}

// Exact 24x24 paths from @iconify-json/pixelarticons so canvas badges match UIcon.
const ICON_PATHS = {
  clock: 'M6 2h12v2H6zM2 6h2v12H2zm18 0h2v12h-2zm-2-2h2v2h-2zM4 4h2v2H4zm2 18h12v-2H6zm12-2h2v-2h-2zM4 20h2v-2H4zm7-14h2v7h-2zm2 7h2v2h-2zm2 2h2v2h-2z',
  calendar: 'M5 4h14v2H5zm0 16h14v2H5zM3 10h2v10H3zm0-4h2v2H3zm16 0h2v2h-2zm0 4h2v10h-2zM3 8h18v2H3zm12-6h2v2h-2zM7 2h2v2H7z',
  zap: 'M4 13h8v6h2v2h-2v2h-2v-8H2v-4h2zm12 6h-2v-2h2zm2-2h-2v-2h2zm2-2h-2v-2h2zm-6-6h8v4h-2v-2h-8V5h-2V3h2V1h2zm-8 2H4V9h2zm2-2H6V7h2zm2-2H8V5h2z',
} as const

type ChipIcon = keyof typeof ICON_PATHS

function drawChip(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  text: string,
  colors: { bg: string; border: string; ink: string },
  fontSize = 30,
  icon?: ChipIcon,
): number {
  ctx.font = `400 ${fontSize}px "Jersey 15", sans-serif`
  const padX = 18
  const iconSize = icon ? 22 : 0
  const iconGap = icon ? 10 : 0
  const height = fontSize + 20
  const width = Math.ceil(ctx.measureText(text).width) + padX * 2 + iconSize + iconGap
  drawRoundedRect(ctx, x, y, width, height, 8)
  ctx.fillStyle = colors.bg
  ctx.fill()
  ctx.lineWidth = 3
  ctx.strokeStyle = colors.border
  ctx.stroke()

  let textX = x + padX
  if (icon && typeof Path2D !== 'undefined') {
    ctx.save()
    const scale = iconSize / 24
    ctx.translate(x + padX, Math.round(y + (height - iconSize) / 2))
    ctx.scale(scale, scale)
    ctx.fillStyle = colors.ink
    ctx.fill(new Path2D(ICON_PATHS[icon]))
    ctx.restore()
    textX += iconSize + iconGap
  }

  ctx.fillStyle = colors.ink
  ctx.textBaseline = 'middle'
  ctx.fillText(text, textX, y + height / 2 + 1)
  return width
}

const PIXEL_CHECK = [
  '......#',
  '.....##',
  '....##.',
  '#..##..',
  '####...',
  '.##....',
]
const PIXEL_CROSS = [
  '##...##',
  '.##.##.',
  '..###..',
  '..###..',
  '.##.##.',
  '##...##',
]

function drawPixelMark(ctx: CanvasRenderingContext2D, rows: readonly string[], cx: number, cy: number, scale: number, color: string) {
  const startX = cx - (7 * scale) / 2
  const startY = cy - (6 * scale) / 2
  ctx.fillStyle = color
  rows.forEach((row, r) => {
    for (let c = 0; c < row.length; c++) {
      if (row[c] === '#') {
        ctx.fillRect(Math.round(startX + c * scale), Math.round(startY + r * scale), scale, scale)
      }
    }
  })
}

export async function blobToDataUrl(blob: Blob): Promise<string | null> {
  return await new Promise(resolve => {
    try {
      const reader = new FileReader()
      reader.onload = () => resolve(typeof reader.result === 'string' ? reader.result : null)
      reader.onerror = () => resolve(null)
      reader.readAsDataURL(blob)
    } catch {
      resolve(null)
    }
  })
}

async function ensureJerseyFont() {
  if (typeof document === 'undefined' || !document.fonts) return
  try {
    await Promise.allSettled([
      document.fonts.load('400 108px "Jersey 15"'),
      document.fonts.load('400 36px "Jersey 15"'),
      document.fonts.load('400 30px "Jersey 15"'),
      document.fonts.load('400 20px "Jersey 15"'),
    ])
    await document.fonts.ready
    const loaded = [...document.fonts].some(
      face => face.family.replace(/['"]/g, '') === 'Jersey 15' && face.status === 'loaded',
    )
    if (!loaded && typeof FontFace !== 'undefined') {
      const face = new FontFace('Jersey 15', "url('/fonts/Jersey15-latin.woff2') format('woff2')", {
        weight: '400',
        style: 'normal',
      })
      const ready = await face.load()
      document.fonts.add(ready)
    }
  } catch {
    // Proceed even if Font Loading API rejects.
  }
}

export async function renderShareCardBlob(
  card: ShareCardData,
  showAnswers = false,
  flagStyle: FlagStyle = 'real',
): Promise<Blob | null> {
  if (typeof document === 'undefined') return null

  await ensureJerseyFont()

  const canvas = document.createElement('canvas')
  canvas.width = CARD_W
  canvas.height = CARD_H
  const ctx = canvas.getContext('2d')
  if (!ctx) return null

  const answers = showAnswers ? (card.answers || []) : []
  const isWin = card.results.every(Boolean)
  const [logoImg, spriteImg, starfieldImg, globeImg, ...answerImgs] = await Promise.all([
    loadImage('/images/group-6.svg'),
    loadImage(card.character === 'Edson' ? edsonSheet : guilhermeSheet),
    loadImage('/images/game-starfield.webp'),
    loadImage('/images/globo-tile.webp'),
    ...Array.from({ length: 9 }, (_, i) => {
      const answer = answers[i]
      return showAnswers && answer ? loadAnswerImage(answer, flagStyle) : Promise.resolve(null)
    }),
  ])

  // Base GeoBingo space background
  ctx.fillStyle = PALETTE.bgDeep
  ctx.fillRect(0, 0, CARD_W, CARD_H)
  if (starfieldImg && starfieldImg.naturalWidth > 0) {
    drawCoverImage(ctx, starfieldImg, 0, 0, CARD_W, CARD_H)
  } else {
    const bg = ctx.createLinearGradient(0, 0, CARD_W, CARD_H)
    bg.addColorStop(0, PALETTE.bgDeep)
    bg.addColorStop(1, PALETTE.surface)
    ctx.fillStyle = bg
    ctx.fillRect(0, 0, CARD_W, CARD_H)
  }

  // Outer card panel
  const pad = 28
  const panelX = pad
  const panelY = pad
  const panelW = CARD_W - pad * 2
  const panelH = CARD_H - pad * 2

  ctx.save()
  drawRoundedRect(ctx, panelX, panelY, panelW, panelH, 24)
  ctx.clip()

  ctx.fillStyle = PALETTE.surface
  ctx.fillRect(panelX, panelY, panelW, panelH)
  if (starfieldImg && starfieldImg.naturalWidth > 0) {
    ctx.globalAlpha = 0.72
    drawCoverImage(ctx, starfieldImg, panelX, panelY, panelW, panelH)
    ctx.globalAlpha = 1
  }

  // Cropped pixel-art planet peeking from the bottom-left corner, matching /game.
  if (globeImg && globeImg.naturalWidth > 0) {
    const globeW = Math.round(panelW * 0.58)
    const globeH = Math.round(globeW * (globeImg.naturalHeight / globeImg.naturalWidth))
    ctx.save()
    ctx.imageSmoothingEnabled = false
    ctx.drawImage(
      globeImg,
      panelX - Math.round(panelW * 0.06),
      panelY + panelH - globeH + Math.round(globeH * 0.08),
      globeW,
      globeH,
    )
    ctx.restore()
  }

  // Subtle dark scrim so logo, stats and text remain crisp over the planet.
  const scrim = ctx.createLinearGradient(panelX, panelY, panelX + panelW, panelY + panelH)
  scrim.addColorStop(0, 'rgba(8, 9, 18, 0.72)')
  scrim.addColorStop(0.55, 'rgba(22, 23, 42, 0.56)')
  scrim.addColorStop(1, 'rgba(8, 9, 18, 0.76)')
  ctx.fillStyle = scrim
  ctx.fillRect(panelX, panelY, panelW, panelH)

  // Top accent bar
  const stripe = ctx.createLinearGradient(panelX, panelY, panelX + panelW, panelY)
  stripe.addColorStop(0, PALETTE.accent)
  stripe.addColorStop(1, PALETTE.primary)
  ctx.fillStyle = stripe
  ctx.fillRect(panelX, panelY, panelW, 10)
  ctx.restore()

  drawRoundedRect(ctx, panelX, panelY, panelW, panelH, 24)
  ctx.lineWidth = 4
  ctx.strokeStyle = PALETTE.borderStrong
  ctx.stroke()

  // Left column layout
  const leftX = panelX + 48
  const leftMaxW = 580

  let cursorY = panelY + 54
  if (logoImg && logoImg.naturalWidth > 0) {
    const logoH = 56
    const logoW = Math.round((logoImg.naturalWidth / logoImg.naturalHeight) * logoH)
    ctx.drawImage(logoImg, leftX, cursorY, logoW, logoH)
  } else {
    ctx.font = '400 54px "Jersey 15", sans-serif'
    ctx.fillStyle = PALETTE.ink
    ctx.textBaseline = 'top'
    ctx.fillText(card.title, leftX, cursorY)
  }

  cursorY += 80
  if (card.title !== 'GeoBingo') {
    ctx.font = '400 30px "Jersey 15", sans-serif'
    ctx.fillStyle = PALETTE.accentSoft
    ctx.textBaseline = 'top'
    ctx.fillText(truncateText(ctx, card.title, leftMaxW), leftX, cursorY)
    cursorY += 40
  } else {
    cursorY += 16
  }

  // Headline: "Bingo!" or the score
  ctx.font = '400 108px "Jersey 15", sans-serif'
  ctx.fillStyle = isWin ? PALETTE.successInk : PALETTE.ink
  ctx.textBaseline = 'top'
  ctx.fillText(truncateText(ctx, card.headline, leftMaxW), leftX, cursorY)
  cursorY += 116

  if (card.playerName?.trim()) {
    ctx.font = '400 36px "Jersey 15", sans-serif'
    ctx.fillStyle = PALETTE.inkSoft
    ctx.textBaseline = 'top'
    ctx.fillText(truncateText(ctx, card.playerName.trim(), leftMaxW), leftX, cursorY)
    cursorY += 54
  } else {
    cursorY += 18
  }

  // Stat chips
  const chips: Array<{ text: string; icon?: ChipIcon; colors: { bg: string; border: string; ink: string } }> = [
    {
      text: card.timeText,
      icon: 'clock',
      colors: { bg: 'rgba(32, 34, 55, 0.92)', border: PALETTE.borderPanel, ink: PALETTE.inkSoft },
    },
  ]
  if (card.subtitle) {
    chips.push({
      text: card.subtitle,
      icon: card.subtitleIcon,
      colors: { bg: 'rgba(39, 51, 68, 0.92)', border: PALETTE.accent, ink: PALETTE.accentSoft },
    })
  }
  if (card.streakCount && card.streakCount > 0 && card.streakLabel) {
    chips.push({
      text: card.streakLabel,
      icon: 'zap',
      colors: { bg: 'rgba(58, 49, 28, 0.92)', border: PALETTE.warningBorder, ink: PALETTE.warningInk },
    })
  }

  let chipX = leftX
  let chipY = cursorY
  const chipGap = 12
  const chipWrapWidth = spriteImg && spriteImg.naturalWidth > 0 ? leftMaxW - 126 : leftMaxW
  for (const chip of chips) {
    ctx.font = '400 30px "Jersey 15", sans-serif'
    const iconExtra = chip.icon ? 32 : 0
    const estW = Math.ceil(ctx.measureText(chip.text).width) + 36 + iconExtra
    if (chipX > leftX && chipX + estW > leftX + chipWrapWidth) {
      chipX = leftX
      chipY += 62
    }
    chipX += drawChip(ctx, chipX, chipY, chip.text, chip.colors, 30, chip.icon) + chipGap
  }

  // Bottom URL host + pixel-art assistant sprite
  const bottomY = panelY + panelH - 46
  const hostText = displayShareHost(card.url)
  if (hostText) {
    ctx.font = '400 28px "Jersey 15", sans-serif'
    ctx.fillStyle = PALETTE.inkMuted
    ctx.textBaseline = 'bottom'
    ctx.fillText(truncateText(ctx, hostText, 440), leftX, bottomY)
  }

  if (spriteImg && spriteImg.naturalWidth > 0) {
    const frameW = spriteImg.naturalWidth / 8
    const frameH = spriteImg.naturalHeight / 5
    const drawSize = 104
    ctx.save()
    ctx.imageSmoothingEnabled = false
    ctx.drawImage(
      spriteImg,
      7 * frameW,
      (isWin ? 3 : 4) * frameH,
      frameW,
      frameH,
      leftX + leftMaxW - drawSize - 6,
      panelY + panelH - drawSize - 24,
      drawSize,
      drawSize,
    )
    ctx.restore()
  }

  // Right column: framed 3x3 result grid
  const gridFrameSize = 444
  const gridFrameX = panelX + panelW - gridFrameSize - 44
  const gridFrameY = Math.round(panelY + (panelH - gridFrameSize) / 2)
  drawRoundedRect(ctx, gridFrameX, gridFrameY, gridFrameSize, gridFrameSize, 20)
  ctx.fillStyle = 'rgba(22, 23, 42, 0.9)'
  ctx.fill()
  ctx.lineWidth = 4
  ctx.strokeStyle = PALETTE.borderPanel
  ctx.stroke()

  const innerPad = 20
  const gap = 12
  const tileSize = Math.floor((gridFrameSize - innerPad * 2 - gap * 2) / 3)
  const gridStartX = gridFrameX + innerPad
  const gridStartY = gridFrameY + innerPad

  for (let i = 0; i < 9; i++) {
    const row = Math.floor(i / 3)
    const col = i % 3
    const tx = gridStartX + col * (tileSize + gap)
    const ty = gridStartY + row * (tileSize + gap)
    const answer = answers[i]
    const answerMedia = answerImgs[i]

    drawRoundedRect(ctx, tx, ty, tileSize, tileSize, 12)
    ctx.fillStyle = card.results[i] ? PALETTE.successBg : PALETTE.dangerBg
    ctx.fill()
    ctx.lineWidth = 4
    ctx.strokeStyle = card.results[i] ? PALETTE.successBorder : PALETTE.dangerBorder
    ctx.stroke()

    const cx = tx + tileSize / 2
    const cy = ty + tileSize / 2

    if (showAnswers && answer) {
      if (answerMedia) {
        const maxFlagW = 70
        const maxFlagH = 46
        const scale = Math.min(maxFlagW / answerMedia.img.naturalWidth, maxFlagH / answerMedia.img.naturalHeight)
        const drawW = Math.round(answerMedia.img.naturalWidth * scale)
        const drawH = Math.round(answerMedia.img.naturalHeight * scale)
        ctx.save()
        ctx.imageSmoothingEnabled = !answerMedia.local
        ctx.drawImage(answerMedia.img, Math.round(cx - drawW / 2), Math.round(ty + 22 + (maxFlagH - drawH) / 2), drawW, drawH)
        ctx.restore()

        ctx.font = '400 20px "Jersey 15", sans-serif'
        ctx.fillStyle = PALETTE.ink
        ctx.textAlign = 'center'
        ctx.textBaseline = 'top'
        const lines = wrapTwoLines(ctx, answer.name, tileSize - 14)
        const lineStartY = lines.length === 1 ? ty + 84 : ty + 75
        lines.forEach((line, lineIdx) => {
          ctx.fillText(line, cx, lineStartY + lineIdx * 19)
        })
        ctx.textAlign = 'left'
      } else {
        ctx.font = '400 22px "Jersey 15", sans-serif'
        ctx.fillStyle = PALETTE.ink
        ctx.textAlign = 'center'
        ctx.textBaseline = 'middle'
        const lines = wrapTwoLines(ctx, answer.name, tileSize - 16)
        const startY = lines.length === 1 ? cy : cy - 11
        lines.forEach((line, lineIdx) => {
          ctx.fillText(line, cx, startY + lineIdx * 22)
        })
        ctx.textAlign = 'left'
      }
    } else if (card.results[i]) {
      drawPixelMark(ctx, PIXEL_CHECK, cx, cy, 8, PALETTE.successInk)
    } else {
      drawPixelMark(ctx, PIXEL_CROSS, cx, cy, 8, PALETTE.dangerInk)
    }
  }

  return await new Promise<Blob | null>(resolve => {
    try {
      canvas.toBlob(blob => resolve(blob), 'image/png')
    } catch {
      resolve(null)
    }
  })
}
