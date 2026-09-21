export type EstadoCelula = 'vazio' | 'preenchido' | 'certo' | 'errado'

export interface Celula {
  pais: string | null
  estado: EstadoCelula
}