<script setup lang="ts">
defineProps<{
  variante: 'vitoria' | 'derrota'
  titulo: string
  texto: string
  imagem: string
  alt: string
  primario: string
  secundario: string
}>()

const aberto = defineModel<boolean>('open', { required: true })

const emit = defineEmits<{ primario: []; secundario: [] }>()
</script>

<template>
  <UModal
    v-model:open="aberto"
    :title="titulo"
    :description="texto"
    :dismissible="false"
    :ui="{ content: 'sm:max-w-xl overflow-hidden bg-geo-noite text-white ring-white/10' }"
  >
    <template #content>
      <div
        class="h-1.5 w-2/5"
        :class="variante === 'vitoria' ? 'bg-geo-certo' : 'bg-geo-errado'"
      />

      <div class="flex flex-col items-center gap-6 px-20 py-8 text-center sm:px-12">
        <h2 class="text-xl font-semibold sm:text-2xl">{{ titulo }}</h2>

        <img :src="imagem" :alt="alt" class="w-48 sm:w-64" />

        <p class="max-w-sm text-base font-light sm:text-lg">{{ texto }}</p>

        <div class="flex w-full flex-col gap-3 sm:flex-row">
          <UButton
            block
            size="xl"
            class="rounded-sm bg-geo-azul text-lg font-semibold text-white hover:bg-geo-azul/90"
            @click="emit('primario')"
          >
            {{ primario }}
          </UButton>
          <UButton
            block
            size="xl"
            class="rounded-sm bg-white/90 text-lg font-normal text-geo-noite hover:bg-white"
            @click="emit('secundario')"
          >
            {{ secundario }}
          </UButton>
        </div>
      </div>
    </template>
  </UModal>
</template>