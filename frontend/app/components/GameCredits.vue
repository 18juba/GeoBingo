<script setup lang="ts">
const open = defineModel<boolean>('open', { required: true })
const { t } = useI18n()

const team = [
  { name: 'Stephany Oliveira', portfolio: 'https://www.stephanyportfolio.work/' },
  { name: 'Jorge Lucas', portfolio: 'https://jorge-lucas.vercel.app/' },
] as const

const resources = [
  { name: 'Flag CDN', note: 'Bandeiras', url: 'https://flagcdn.com/', translateNote: true },
  { name: 'REST Countries', note: 'Dados dos países', url: 'https://restcountries.com/', translateNote: true },
  { name: 'Pixelarticons', note: 'Gerrit Halfmann · MIT', url: 'https://github.com/halfmage/pixelarticons', translateNote: false },
] as const

const linkClass = 'inline-flex min-h-10 shrink-0 items-center gap-1 text-[18px] text-[var(--color-accent-soft)] underline underline-offset-[3px] hover:text-white focus-visible:rounded-[2px] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-focus)]'
</script>

<template>
  <GameDialog
    v-model:open="open"
    size="lg"
    :title="t('Créditos')"
    :description="t('Equipe do GeoBingo e recursos usados no jogo.')"
    :close-label="t('Fechar créditos')"
    flow
  >
    <div class="dialog-scroll grid min-h-0 gap-4 overflow-auto px-7 pt-5 pb-6 max-[480px]:px-4">
      <h2 class="text-[clamp(30px,4vw,40px)] leading-none font-normal">{{ t('Créditos') }}</h2>

      <div class="grid grid-cols-2 gap-x-8 gap-y-5 max-[600px]:grid-cols-1">
        <section aria-labelledby="credits-team" class="grid content-start gap-1.5">
          <h3 id="credits-team" class="text-[20px] leading-none font-normal text-[var(--color-accent)]">{{ t('Equipe do GeoBingo') }}</h3>
          <ul class="divide-y divide-[var(--color-border-subtle)]/70">
            <li
              v-for="person in team"
              :key="person.name"
              class="flex items-center justify-between gap-3 py-2.5 first:pt-1.5 last:pb-0"
            >
              <strong class="min-w-0 text-[22px] leading-[1.1] font-normal text-white [overflow-wrap:anywhere]">{{ person.name }}</strong>
              <a
                :class="linkClass"
                :href="person.portfolio"
                target="_blank"
                rel="noopener noreferrer"
                :aria-label="t('Portfólio de {name}', { name: person.name })"
              >
                {{ t('Portfólio') }}
                <UIcon name="i-pixelarticons-external-link" class="size-3.5 shrink-0 opacity-75" aria-hidden="true" />
              </a>
            </li>
          </ul>
        </section>

        <section aria-labelledby="credits-resources" class="grid content-start gap-1.5">
          <h3 id="credits-resources" class="text-[20px] leading-none font-normal text-[var(--color-accent)]">{{ t('Recursos') }}</h3>
          <ul class="divide-y divide-[var(--color-border-subtle)]/70">
            <li
              v-for="item in resources"
              :key="item.name"
              class="flex items-center justify-between gap-3 py-2.5 first:pt-1.5 last:pb-0"
            >
              <div class="min-w-0">
                <strong class="block text-[22px] leading-[1.1] font-normal text-white [overflow-wrap:anywhere]">{{ item.name }}</strong>
                <span class="text-[16px] leading-[1.15] text-[var(--color-ink-muted)]">{{ item.translateNote ? t(item.note) : item.note }}</span>
              </div>
              <a
                :class="linkClass"
                :href="item.url"
                target="_blank"
                rel="noopener noreferrer"
                :aria-label="t('Abrir {name}', { name: item.name })"
              >
                <UIcon name="i-pixelarticons-external-link" class="size-4 shrink-0" aria-hidden="true" />
              </a>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </GameDialog>
</template>
