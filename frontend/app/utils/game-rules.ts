// Only public clues enter the assistant; it never receives countries or verdicts.
export function reasoningHint(cell: number, attempt: number, rows: string[], columns: string[]) {
  return [
    ['Releia a pista da linha: {clue}', rows[Math.floor(cell / 3)] || ''],
    ['Releia a pista da coluna: {clue}', columns[cell % 3] || ''],
    ['Cruze as duas condições e compare possibilidades mentalmente antes de escolher.', ''],
  ][attempt % 3]!
}
