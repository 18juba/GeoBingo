import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { readFile, mkdir } from 'node:fs/promises'
const require = createRequire(import.meta.url)
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright')
const catalog = JSON.parse(await readFile(new URL('../app/utils/board-countries.json', import.meta.url), 'utf8'))
const baseURL = process.env.TEST_BASE_URL || 'http://127.0.0.1:3015'
const upstream = process.env.TEST_UPSTREAM_URL || 'http://127.0.0.1:8080'
const screenshotDir = process.env.TEST_SCREENSHOTS

async function speechProbe(context) {
  await context.addInitScript(() => {
    if (!localStorage.getItem('geobingo-settings')) localStorage.setItem('geobingo-settings', JSON.stringify({voice:true, language:'pt-BR',interfaceLanguage:'pt-BR'}))
    window.__speech = { spoken: [], paused: 0, resumed: 0, cancelled: 0 }
    let timer, current, generation = 0, paused = false
    const complete = (utterance, token) => {
      if (!utterance || window.__speech.hold) return
      timer = setTimeout(() => { if (token === generation && !paused && !window.__speech.hold) utterance.onend?.() }, 70)
    }
    const speech = {
      cancel() { generation++; clearTimeout(timer); current = null; paused = false; window.__speech.cancelled++ },
      pause() { paused = true; clearTimeout(timer); window.__speech.paused++ },
      resume() { paused = false; complete(current, generation); window.__speech.resumed++ },
      speak(utterance) {
        window.__speech.spoken.push({ text: utterance.text, lang: utterance.lang })
        current = utterance; complete(utterance, ++generation)
      },
    }
    Object.defineProperty(window, 'speechSynthesis', { value: speech, configurable: true })
  })
}
async function choose(page, index, country) {
  await page.locator('.board .cell').nth(index).click()
  await page.getByRole('combobox').fill(country.name)
  await page.locator('#country-option-' + country.code).click()
  await page.getByRole('dialog').waitFor({ state: 'hidden' })
  await page.waitForFunction(() => document.activeElement?.classList.contains('cell'))
}
for (const [width, height] of [[1280, 900], [360, 900], [1366, 600]]) test(`game, languages, reports and accessibility (${width}×${height})`, { timeout: 180000 }, async () => {
  const browser = await chromium.launch({ headless: true, channel: process.env.TEST_BROWSER_CHANNEL })
  const context = await browser.newContext({ viewport: { width, height }, reducedMotion: 'reduce' })
  await speechProbe(context)
  const page = await context.newPage()
  const errors = []
  page.on('pageerror', error => errors.push(error.message))
  page.on('console', message => {
    if (/hydration (completed but contains )?(node |text |children )?mismatch/i.test(message.text())) errors.push(message.text())
  })
  try {
    await fetch(upstream + '/__test/reset', { method: 'POST' })
    await page.goto(baseURL)
    await page.waitForFunction(() => document.getElementById('__nuxt')?.__vue_app__?.config.globalProperties.$nuxt?.isHydrating === false, null, { timeout: 60000 })
    await page.getByRole('button', { name: 'Jogar', exact: true }).click()
    if (width >= 1280) {
      const setupButtons = await page.getByRole('dialog').locator('button.whitespace-nowrap').evaluateAll(buttons => buttons.map(b => b.getBoundingClientRect().top))
      assert.ok(setupButtons.length > 0 && setupButtons.every(y => Math.abs(y - setupButtons[0]) <= 2), 'GameSetup buttons should stay on one row on desktop')
    }
    await page.getByRole('button', { name: 'Começar partida', exact: true }).click()
    const nameInput = page.getByLabel('Nome ou apelido')
    const startAction = page.getByRole('button', { name: 'Começar partida' })
    await nameInput.waitFor()
    await nameInput.fill('QA GeoBingo')
    const [nameLabel, startButton] = await Promise.all([
      page.locator('label[for="player-name"]').boundingBox(),
      startAction.boundingBox(),
    ])
    assert.ok(nameLabel && startButton)
    assert.ok(startButton.y >= 0 && startButton.y + startButton.height <= height, 'Start button should remain visible')
    await startAction.click()
    await page.getByRole('radio', { name: 'Edson', exact: true }).press('Space')
    await page.getByRole('button', { name: 'Jogar com Edson' }).click()
    await page.locator('aside [data-character="Edson"]').waitFor()
    await page.waitForURL(url => url.pathname === '/game' && url.searchParams.get('session') === 'resume')
    await page.locator('.board .cell').first().waitFor()
    if (height === 600) {
      const bounds = await page.getByRole('button', { name: 'Enviar cartela', exact: true }).boundingBox()
      assert.ok(bounds && bounds.y >= 0 && bounds.y + bounds.height <= height)
    }
    const beforeSubmit = await (await fetch(upstream + '/__test/calls')).json()
    assert.ok(beforeSubmit.every(call => !/guesses|validate/.test(call.path)))
    const brazil = catalog.find(p => p.code === 'br')
    const wrong = catalog.find(p => p.code === 'af')
    await choose(page, 0, brazil)
    await choose(page, 1, wrong)
    assert.equal(await page.locator('.cell.correct,.cell.wrong,.cell small').count(), 0)
    assert.doesNotMatch(await page.locator('.board').getAttribute('aria-label') || '', /correto|incorreto/i)
    assert.doesNotMatch((await page.locator('.board .cell').nth(1).getAttribute('aria-label')), /correto|incorreto/i)
    await page.locator('.bubble').filter({ hasText: /Fato curado \d+ sobre AFG/ }).waitFor()
    const sprite = page.locator('aside .assistant-sprite')
    assert.equal(await sprite.getAttribute('data-pose'), 'explain')
    assert.equal(await sprite.evaluate(el => getComputedStyle(el).animationName), 'none')
    assert.doesNotMatch(await page.locator('aside').getAttribute('class') || '', /success-border/)
    for (let i = 0; i < 3; i++) await page.locator('aside .action').click()
    assert.doesNotMatch(await page.locator('aside').innerText(), /Kabul|Brasília|Brasil|Acertou|Tente de novo|combina com/i)

    // A real POST must succeed while the route and answers remain intact.
    await page.getByRole('button', { name: 'Reportar problema', exact: true }).click()
    const report = page.getByRole('dialog')
    await report.getByLabel('Título do problema', { exact: true }).fill('QA automated report')
    await report.getByLabel('Descreva o problema', { exact: true }).fill('Local regression test; safe to delete this report.')
    const response = page.waitForResponse(r => r.url().endsWith('/api/reports') && r.request().method() === 'POST')
    await report.getByRole('button', { name: 'Enviar', exact: true }).click()
    assert.equal((await response).status(), 201)
    await report.getByRole('status').filter({ hasText: 'Relato enviado.' }).waitFor()
    await report.getByRole('button', { name: 'Fechar reporte' }).click()
    await report.waitFor({ state: 'hidden' })
    assert.equal(new URL(page.url()).pathname, '/game')
    assert.match(await page.locator('.cell').first().innerText(), /Brasil/)

    // Switch language via the main menu selector and resume keeping answers, player and timer.
    await page.locator('.back').click()
    const exitToSwitch = page.getByRole('dialog')
    await exitToSwitch.getByRole('button', { name: 'Sair para o menu' }).click()
    await page.getByRole('button', { name: 'English (United States)', exact: true }).click()
    await page.getByRole('button', { name: 'Play', exact: true }).click()
    await page.getByRole('button', { name: 'Resume game', exact: true }).click()
    await page.getByRole('heading', { name: 'Daily board' }).waitFor()
    assert.match(await page.locator('.cell').first().innerText(), /Brazil/)
    assert.match(await page.locator('header').innerText(), /QA GeoBingo/)
    await page.waitForTimeout(800)
    await page.waitForFunction(() => document.querySelector('.assistant-reading button[aria-pressed]')?.disabled)
    await page.evaluate(() => { window.__speech.hold = true })
    await page.locator('.assistant-reading').getByRole('button', { name: 'Read screen', exact: true }).click()
    await page.locator('.assistant-reading').getByRole('button', { name: 'Pause', exact: true }).click()
    await page.locator('.assistant-reading').getByRole('button', { name: 'Resume reading' }).click()
    await page.locator('.assistant-reading').getByRole('button', { name: 'Stop', exact: true }).click()
    await page.locator('.assistant-reading').getByRole('button', { name: 'Repeat', exact: true }).click()
    await page.waitForFunction(() => window.__speech.spoken.length > 0)
    const speech = await page.evaluate(() => window.__speech)
    assert.ok(speech.paused && speech.resumed && speech.cancelled)
    assert.ok(speech.spoken.every(item => item.lang === 'pt-BR'))
    assert.ok(speech.spoken.every(item => !/Correct|Incorrect|Kabul|Brasília/.test(item.text)))
    await page.locator('.assistant-reading').getByRole('button', { name: 'Stop', exact: true }).click()

    await page.evaluate(() => { window.__speech.hold = false })
    await page.locator('.back').click()
    const exit = page.getByRole('dialog')
    const rects = await exit.locator('.exit-actions button').evaluateAll(buttons => buttons.map(button => {
      const rect = button.getBoundingClientRect()
      return { x: rect.x, y: rect.y, right: rect.right, width: rect.width, scroll: button.scrollWidth, client: button.clientWidth }
    }))
    assert.equal(rects[0].y, rects[1].y)
    assert.ok(rects[0].right < rects[1].x && rects.every(rect => rect.scroll <= rect.client + 1))
    if (screenshotDir) { await mkdir(screenshotDir, { recursive: true }); await page.screenshot({ path: `${screenshotDir}/exit-${width}.png` }) }
    await exit.getByRole('button', { name: 'Leave to menu' }).click()
    await page.getByRole('button', { name: 'Español (España)' }).click()
    await page.getByRole('button', { name: 'Jugar', exact: true }).click()
    await page.getByRole('button', { name: 'Retomar partida', exact: true }).click()
    await page.getByRole('heading', { name: 'Cartón del día' }).waitFor()
    const used = new Set(['br', 'af'])
    for (let i = 2; i < 9; i++) {
      const country = catalog.find(p => p.code === ['br','af','uy','ao','pt','st','al','dz','ad'][i])
      assert.ok(country)
      used.add(country.code)
      await choose(page, i, country)
    }
    assert.equal(await page.locator('.cell.correct,.cell.wrong,.cell small').count(), 0)
    // Upstream failure must preserve all nine answers and reveal no partial results.
    await fetch(upstream + '/__test/config', {method:'POST',body:JSON.stringify({failValidation:true})})
    await page.getByRole('button', { name: 'Enviar cartón', exact: true }).click()
    await page.getByRole('alert').filter({hasText:'Se conservaron tus respuestas.'}).waitFor()
    assert.equal(await page.locator('.cell.correct,.cell.wrong').count(),0)
    assert.match(await page.locator('.cell').first().innerText(),/Brasil/)
    await fetch(upstream + '/__test/config', {method:'POST',body:JSON.stringify({})})
    await page.getByRole('button', { name: 'Enviar cartón', exact: true }).click()
    await page.locator('.board.readonly').waitFor()
    assert.equal(await page.getByRole('dialog').count(), 0)
    assert.equal(await page.locator('.cell.correct').count(), 8)
    assert.equal(await page.locator('.cell.wrong').count(), 1)
    assert.equal(await page.locator('.cell small').count(), 9)
    await page.getByRole('button', { name: 'Jugar otra vez', exact: true }).waitFor()
    assert.match(await page.locator('.cell.wrong').getAttribute('aria-label'), /Incorrecto/)
    assert.equal(await page.evaluate(() => JSON.parse(localStorage.getItem('geobingo-history')).at(-1).countries[0]), 'br')
    if (screenshotDir) await page.screenshot({ path: `${screenshotDir}/results-${width}.png`, fullPage: true })

    await page.goto(baseURL + '/configuracoes')
    await page.getByRole('heading', { name: 'Configuración', exact: true }).waitFor()
    await page.getByRole('group', { name: 'Idioma de la voz', exact: true }).getByRole('button', { name: 'English (United States)' }).click()
    await page.reload()
    await page.getByRole('heading', { name: 'Configuración', exact: true }).waitFor()
    const settings = await page.evaluate(() => JSON.parse(localStorage.getItem('geobingo-settings')))
    assert.equal(settings.interfaceLanguage, 'es-ES'); assert.equal(settings.language, 'en-US')
    await page.waitForFunction(() => window.__speech.spoken.some(item => item.lang === 'en-US'))
    await page.getByRole('switch').click()
    await page.getByRole('link', { name: 'Volver al menú', exact: true }).click()
    await page.getByRole('button', { name: 'Reportar un problema', exact: true }).click()
    await page.getByRole('dialog').getByRole('button', { name: 'Cerrar reporte' }).click()
    if (width >= 1280) {
      await page.goto(baseURL + '/passaporte')
      await page.getByRole('group', { name: 'Filtrar por continente' }).waitFor()
      const chipTops = await page.getByRole('group', { name: 'Filtrar por continente' }).locator('button').evaluateAll(btns => btns.map(b => b.getBoundingClientRect().top))
      assert.ok(chipTops.length === 8 && chipTops.every(y => Math.abs(y - chipTops[0]) <= 2), 'Passport continent chips should stay on one row on desktop')
    }
    assert.deepEqual(errors, [])
    console.log(`PASS ${width}px: neutral answers, hints, persisted reports, language independence, keyboard/focus, speech controls, exit alignment, submitted results`)
  } catch (error) {
    if (screenshotDir) {
      await mkdir(screenshotDir, { recursive: true })
      await page.screenshot({ path: `${screenshotDir}/failure-${width}.png`, fullPage: true })
    }
    throw error
  } finally { await browser.close() }
})

test('report API rejects invalid content', async () => {
  for (const body of [{}, { title: ' ', description: 'x' }, { title: 'x'.repeat(101), description: 'x' }]) {
    const response = await fetch(baseURL + '/api/reports', { method: 'POST', headers: { 'content-type': 'application/json' }, body: JSON.stringify(body) })
    assert.equal(response.status, 400)
  }
})

test('keyboard navigation, type-to-search, shortcuts modal and skip link', { timeout: 120000 }, async () => {
  const browser = await chromium.launch({ headless: true, channel: process.env.TEST_BROWSER_CHANNEL })
  const context = await browser.newContext({ viewport: { width: 1280, height: 900 }, reducedMotion: 'reduce' })
  const page = await context.newPage()
  try {
    await fetch(upstream + '/__test/reset', { method: 'POST' })
    await page.goto(baseURL)
    await page.waitForFunction(() => document.getElementById('__nuxt')?.__vue_app__?.config.globalProperties.$nuxt?.isHydrating === false, null, { timeout: 60000 })
    await page.keyboard.press('?')
    await page.getByRole('heading', { name: 'Atalhos de teclado' }).waitFor()
    await page.keyboard.press('Escape')
    await page.getByRole('dialog').waitFor({ state: 'hidden' })
    assert.equal(await page.getByRole('button', { name: 'Atalhos de teclado' }).isVisible(), true)
    assert.equal(await page.locator('kbd').first().isVisible(), true)
    await page.getByRole('button', { name: 'Jogar', exact: true }).focus()
    await page.keyboard.press('ArrowDown')
    assert.equal(await page.evaluate(() => document.activeElement?.textContent?.trim()), 'Cartelas passadas')
    await page.keyboard.press('ArrowUp')
    await page.keyboard.press('Enter')
    await page.getByRole('heading', { name: 'Nova partida' }).waitFor()
    // Pressing Enter on the active mode radio should advance immediately.
    await page.keyboard.press('Enter')
    await page.getByLabel('Nome ou apelido').fill('KB Player')
    await page.keyboard.press('Enter')
    await page.getByRole('button', { name: 'Jogar com Guilherme' }).press('Enter')
    await page.waitForURL(url => url.pathname === '/game' && url.searchParams.get('session') === 'resume')
    await page.locator('.board .cell').first().waitFor()
    await page.locator('.board .cell').first().focus()
    await page.keyboard.press('b')
    await page.getByRole('combobox').waitFor()
    assert.equal(await page.getByRole('combobox').inputValue(), 'b')
    await page.keyboard.press('Escape')
    await page.getByRole('dialog').waitFor({ state: 'hidden' })
    await page.keyboard.press('h')
    await page.locator('aside .assistant-sprite[data-pose="hint"]').waitFor()
    // Pressing Escape on an empty board exits straight back to the menu.
    await page.keyboard.press('Escape')
    await page.waitForURL(url => url.pathname === '/')
    // Pressing Escape on sub-pages returns to the main menu.
    await page.goto(baseURL + '/passaporte')
    await page.getByRole('group', { name: 'Filtrar por continente' }).waitFor()
    const passportSearch = page.getByRole('searchbox', { name: 'Buscar país' })
    await passportSearch.fill('bra')
    await page.keyboard.press('Escape')
    assert.equal(await passportSearch.inputValue(), '')
    assert.equal(new URL(page.url()).pathname, '/passaporte')
    await page.keyboard.press('Escape')
    await page.waitForURL(url => url.pathname === '/')
    // On mobile viewports, KBD hints and the shortcuts modal trigger must stay hidden.
    await page.setViewportSize({ width: 360, height: 800 })
    assert.equal(await page.getByRole('button', { name: 'Atalhos de teclado' }).isVisible(), false)
    assert.equal(await page.locator('kbd:visible').count(), 0)
  } finally { await browser.close() }
})

test('assistant selection, reactions, sound effects and resume', async () => {
  const browser = await chromium.launch({ headless: true, channel: process.env.TEST_BROWSER_CHANNEL })
  try {
    for (const [name, modality, effects] of [['Guilherme', 'practice', 65], ['Edson', 'daily', 0]]) {
      const page = await browser.newPage({ viewport: { width: effects ? 1184 : 360, height: 808 }, reducedMotion: 'reduce' })
      page.setDefaultTimeout(10000)
      await page.addInitScript(level => {
        localStorage.setItem('geobingo-settings', JSON.stringify({ effects: level }))
        window.playedClips = []
        // Audio elements are detached, so listen on each new clip directly.
        const NativeAudio = window.Audio
        window.Audio = class extends NativeAudio {
          constructor(src) {
            super(src)
            this.addEventListener('playing', () => window.playedClips.push(new URL(this.src).pathname))
          }
        }
      }, effects)
      await fetch(upstream + '/__test/reset', { method: 'POST' })
      await page.goto(baseURL + '/game?modality=' + modality)
      await page.getByLabel('Nome ou apelido').fill('Sprite QA')
      await page.getByRole('button', { name: 'Começar partida' }).click()
      const pickerDialog = page.getByRole('dialog')
      await pickerDialog.getByRole('radiogroup', { name: 'Escolha seu assistente' }).waitFor()
      assert.equal(await pickerDialog.locator('img[src="/images/board/in.png"]').count(), 1)
      assert.equal(await pickerDialog.locator('img[src="/images/board/br.png"]').count(), 1)
      if (modality === 'practice') {
        await page.keyboard.press('Escape')
        await page.getByLabel('Nome ou apelido').waitFor()
        assert.equal(await page.getByLabel('Nome ou apelido').inputValue(), 'Sprite QA')
        await page.getByRole('button', { name: 'Começar partida' }).click()
        await pickerDialog.getByRole('radiogroup', { name: 'Escolha seu assistente' }).waitFor()
      }
      if (screenshotDir) {
        await mkdir(screenshotDir, { recursive: true })
        await page.screenshot({ path: `${screenshotDir}/assistants-${modality}.png` })
      }
      await page.locator('label[for="pick-Edson"]').click()
      if (name === 'Guilherme') await page.keyboard.press('ArrowRight')
      assert.equal(await page.getByRole('radio', { name, exact: true }).isChecked(), true)
      if (effects) await page.waitForFunction(() => window.playedClips.includes('/audio/ui/ui_tab_switch.ogg'))
      await page.getByRole('button', { name: 'Jogar com ' + name }).click()
      const sprite = page.locator('aside .assistant-sprite[data-character="' + name + '"]')
      await sprite.waitFor()
      await page.keyboard.press('h')
      await page.locator('aside [data-pose="hint"]').waitFor()
      assert.equal(await sprite.evaluate(el => getComputedStyle(el).animationName), 'none')
      for (const [index, code] of ['af', 'br'].entries()) {
        await page.locator('.board .cell').nth(index).click()
        await page.getByRole('combobox').fill(catalog.find(item => item.code === code).name)
        await page.locator('#country-option-' + code).click()
        const pose = modality === 'daily' ? 'explain' : index === 0 ? 'encourage' : 'celebrate'
        await page.locator('aside [data-pose="' + pose + '"]').waitFor()
      }
      if (effects) await page.waitForFunction(() => window.playedClips.includes('/audio/ui/ui_achievement.ogg'))
      else assert.deepEqual(await page.evaluate(() => window.playedClips), [])
      await page.reload()
      await sprite.waitFor()
      assert.equal(await page.getByRole('radiogroup', { name: 'Escolha seu assistente' }).count(), 0)
      if (modality === 'practice') {
        const remaining = ['ar', 'uy', 'ao', 'pt', 'st', 'al', 'dz', 'ad']
        for (const [i, code] of remaining.entries()) {
          await page.locator('.board .cell').nth(i === 0 ? 0 : i + 1).click()
          await page.getByRole('combobox').fill(catalog.find(item => item.code === code).name)
          await page.locator('#country-option-' + code).click()
          await page.locator('.board .cell.correct').nth(i + 1).waitFor()
        }
        await page.getByRole('dialog').locator('[data-character="Guilherme"][data-pose="celebrate"]').waitFor()
        await page.getByRole('button', { name: 'Jogar novamente' }).click()
        await page.locator('aside .assistant-sprite[data-character="Guilherme"]').waitFor()
        assert.equal(await page.getByRole('radiogroup', { name: 'Escolha seu assistente' }).count(), 0)
        // Changing assistant in Settings updates subsequent games without re-prompting.
        await page.goto(baseURL + '/configuracoes')
        await page.getByRole('radiogroup', { name: 'Assistente' }).waitFor()
        await page.getByRole('radio', { name: 'Edson', exact: true }).click()
        assert.equal(await page.getByRole('radio', { name: 'Edson', exact: true }).getAttribute('aria-checked'), 'true')
        if (screenshotDir) {
          await page.screenshot({ path: `${screenshotDir}/settings-assistant.png` })
        }
        await page.goto(baseURL + '/game?session=new&modality=practice')
        await page.getByLabel('Nome ou apelido').fill('Sprite QA')
        await page.getByRole('button', { name: 'Começar partida' }).click()
        await page.locator('aside .assistant-sprite[data-character="Edson"]').waitFor()
        assert.equal(await page.getByRole('radiogroup', { name: 'Escolha seu assistente' }).count(), 0)
      }
      await page.close()
    }
  } finally { await browser.close() }
})
