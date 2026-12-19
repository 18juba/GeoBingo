export const assistants = {
  Edson: {
    species: 'Pavão-azul',
    presentation: 'o Pavão-azul',
    originFlag: 'in',
    description: 'Calmo e observador. Nativo da Índia e do Sri Lanka, vive em florestas e savanas.',
    greeting: 'Vamos por partes. O que a linha e a coluna têm em comum?',
  },
  Guilherme: {
    species: 'Jandaia-verdadeira',
    presentation: 'a Jandaia-verdadeira',
    originFlag: 'br',
    description: 'Agitado e brincalhão. Nativo do Brasil, vive no Nordeste, em matas secas e na caatinga.',
    greeting: 'Bora! Qual pista a gente segue primeiro?',
  },
} as const

export type AssistantName = keyof typeof assistants
export type AssistantPose = 'idle' | 'hint' | 'celebrate' | 'encourage' | 'explain'

export function isAssistantName(value: unknown): value is AssistantName {
  return typeof value === 'string' && Object.prototype.hasOwnProperty.call(assistants, value)
}
