export const assistants = {
  Edson: {
    species: 'Pavão-azul',
    personality: 'Paciente e observador, ele estuda a cartela e dá uma pista de cada vez.',
    origin: 'Nativo do subcontinente indiano, o pavão-azul vive tanto na Índia quanto no Sri Lanka.',
    greeting: 'Vamos por partes. O que a linha e a coluna têm em comum?',
  },
  Guilherme: {
    species: 'Jandaia-verdadeira',
    personality: 'Falante e brincalhão, ele puxa conversa a cada pista e bate as asas quando você acerta.',
    origin: 'Nativa do Brasil, a jandaia-verdadeira pode ser encontrada até no litoral nordestino.',
    greeting: 'Bora! Qual pista a gente segue primeiro?',
  },
} as const

export type AssistantName = keyof typeof assistants
export type AssistantPose = 'idle' | 'hint' | 'celebrate' | 'encourage' | 'explain'
