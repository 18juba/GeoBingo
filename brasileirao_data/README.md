# Brasileirão Data

Esteira Python independente e **offline** para normalizar arquivos Football.TXT
das Séries A e B do Brasileirão entre 2018 e 2026 em um único JSON. Não coleta
dados da internet, não acessa banco de dados e não altera o backend ou
`countries_data`.

Requer Python **3.11 ou superior**. A execução e os testes usam somente a
biblioteca padrão: não é necessário instalar pacotes nem configurar `.env`.

## Preparar os arquivos

Baixe os TXT originais de
[OpenFootball / South America / Brazil](https://github.com/openfootball/south-america/tree/master/brazil)
e coloque-os em `data/raw/`, preservando os nomes e a codificação UTF-8:

```text
data/raw/
  2018_br1.txt
  2018_br2.txt
  ...
  2025_br1.txt
  2025_br2.txt
  2026_br1.txt
```

`br1` significa Série A; `br2`, Série B. Quando obtiver `2026_br2.txt`, basta
adicioná-lo e executar novamente. A ausência de qualquer ano/divisão é registrada
no JSON; não é necessário inventar um arquivo vazio. Uma pasta sem nenhum TXT,
entretanto, gera erro e não substitui uma saída anterior. Subpastas são aceitas,
mas dois arquivos para o mesmo ano/divisão são rejeitados.

Esta versão trata especificamente o formato encontrado nesses arquivos. Não é
um parser universal de todas as competições e variantes de Football.TXT.

## Executar

Execute os comandos dentro de `brasileirao_data`.

### Windows / PowerShell

```powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m src.main
```

### Linux / macOS

```bash
python3 -m venv .venv
.venv/bin/python -m src.main
```

O ambiente virtual é opcional; também pode usar diretamente `python -m src.main`
ou `python3 -m src.main`. Não é necessário ativá-lo ou instalar o projeto.

A saída é `data/processed/brasileirao.json`. Os caminhos padrão são relativos
à instalação do projeto; caminhos passados nas opções são relativos ao
diretório de execução. Exemplo com opções:

```bash
python -m src.main --input data/raw --output data/processed/brasileirao.json --start-year 2018 --end-year 2026
```

Somente o intervalo solicitado aparece na cobertura. Esta versão aceita
intervalos contidos em 2018–2026. TXT com nome/formato inválido na pasta de
entrada geram erro; não coloque TXT de outras competições ali.

## Conteúdo do JSON

| Seção | Conteúdo |
|---|---|
| `metadata` | Versão do esquema, hash do dataset, período e arquivos de origem com SHA-256 |
| `clubs` | IDs estáveis, nomes de exibição e aliases cadastrados dos clubes observados |
| `seasons` | Cobertura por ano e divisão, contagens e avisos |
| `matches` | Todas as partidas, inclusive pendentes, adiadas e canceladas |

Exemplo de uma partida (dados ilustrativos):

```json
{
  "id": "br-a-2025:cruzeiro-mg:mirassol-sp",
  "season": 2025,
  "division": "A",
  "round": 1,
  "date": "2025-03-29",
  "time": "18:30",
  "home_club_id": "cruzeiro-mg",
  "away_club_id": "mirassol-sp",
  "status": "finished",
  "score": {
    "full_time": {"home": 2, "away": 1},
    "half_time": {"home": 2, "away": 0}
  },
  "winner_club_id": "cruzeiro-mg",
  "source": {
    "file": "2025_br1.txt",
    "line": 12,
    "text": "Cruzeiro EC v Mirassol FC 2-1 (2-0)"
  }
}
```

- `season` é o ano da **edição do campeonato**. `date` é a data efetiva informada
  na fonte. A temporada 2020 pode conter partidas em 2021 devido à pandemia;
  isso não muda a temporada para 2021. Datas sem ano herdam o contexto do
  arquivo, incluindo a virada de dezembro para janeiro.
- `2-1 (2-0)` indica placar final 2–1 e intervalo 2–0. Quando não há informação
  do intervalo, `half_time` é `null`. Placar ausente fica `null`, nunca 0–0.
- `time` herda o horário anterior na mesma data quando omitido no formato da
  fonte. Uma nova data limpa esse contexto; sem horário informado, é `null`.
  Horários não são convertidos para UTC e não têm fuso presumido.
- Rodadas podem reaparecer em blocos posteriores: jogos remarcados continuam
  pertencendo à rodada indicada, independentemente da ordem das linhas.
- `id` usa temporada, divisão, mandante e visitante; não muda se o placar ou
  a data for atualizado. Não é uma numeração que muda a cada execução.
- Cada partida preserva arquivo, linha e texto original. O hash do arquivo
  identifica a revisão utilizada, mesmo que a URL de origem passe a apontar
  para uma versão mais recente.

### Status das partidas

| `status` | Significado |
|---|---|
| `finished` | Há placar final informado na fonte |
| `pending` | Há confronto, mas não há placar nem anotação de adiamento/cancelamento |
| `postponed` | A fonte informa `[postponed]` |
| `cancelled` | A fonte informa `[cancelled]` ou `[canceled]` |
| `awarded` | Resultado administrativo informado como `[awarded]` |

Empates concluídos têm placar e `winner_club_id: null`. Partidas pendentes,
adiadas ou canceladas têm placar final e vencedor `null`. Resultados
administrativos preservam o placar e seu vencedor, mas continuam identificados
como `awarded`: a futura regra de Algozes deve decidir explicitamente se contam.
Esta esteira ainda não determina essa política do jogo.

## Identidade dos clubes

`src/clubs.json` contém IDs fixos e um mapeamento explícito das variantes dos
nomes. Por exemplo, `Flamengo RJ` e `CR Flamengo` representam `flamengo-rj`.
Botafogo-RJ e Botafogo-SP mantêm IDs diferentes. O mesmo clube mantém o ID ao
mudar de divisão. O cadastro considera CA Bragantino / Red Bull Bragantino como
a continuidade esportiva de uma mesma entidade.

Um nome desconhecido **interrompe a geração**, com arquivo e linha no erro.
Revise o clube e acrescente o alias ao cadastro; não há junção automática por
semelhança nem remoção indiscriminada de acentos e identificadores estaduais.
Pode usar outro cadastro com `--clubs caminho/para/clubs.json`.

## Cobertura e qualidade

Todas as combinações de ano e divisão do intervalo solicitado aparecem em
`seasons`:

- `missing`: nenhum arquivo fornecido. As contagens representam **zero registros
  observados**, não um campeonato com zero jogos.
- `partial`: há arquivo, mas a tabela ou os resultados estão incompletos ou
  inconsistentes.
- `complete`: a estrutura contém 20 clubes, todos os 380 confrontos de ida e
  volta, 38 rodadas de dez partidas sem clube repetido na rodada e resultados
  para todos os jogos, incluindo eventuais resultados administrativos.

`complete` é uma validação estrutural do conteúdo fornecido, não uma checagem
independente da veracidade dos resultados. `schedule_complete` e
`results_complete` distinguem calendário completo de placares completos.

Uma temporada passada pode continuar `partial` se a fonte estiver desatualizada.
Os comentários `# Matches 380` e `# Teams 20` não bastam para declará-la completa;
o programa conta e confere os registros. Linhas não reconhecidas, aliases
desconhecidos, placares incoerentes e confrontos duplicados geram erro, em vez
de serem descartados silenciosamente. O JSON anterior só é substituído após
validar todo o novo documento, por gravação atômica.

Reexecutar com os mesmos arquivos e cadastro gera o mesmo conteúdo e
`dataset_version`. Não há timestamp variável de execução no documento.
Atualizar um TXT recompõe o catálogo; não acumula cópias antigas das partidas.

Para visualizar um relatório de um JSON gerado:

```bash
python -m src.inspect
```

Para salvar esse relatório opcionalmente:

```bash
python -m src.inspect > data/processed/inspect.json
```

## Testes

```bash
python -m unittest discover -s tests -v
```

Os testes são independentes de rede e criam seus próprios arquivos temporários.
Para incluir a validação de seus TXT reais, defina `BRASILEIRAO_TXT_DIR`:

```powershell
$env:BRASILEIRAO_TXT_DIR = (Resolve-Path data/raw).Path
.\.venv\Scripts\python.exe -m unittest discover -s tests -v
```

```bash
BRASILEIRAO_TXT_DIR="$PWD/data/raw" .venv/bin/python -m unittest discover -s tests -v
```

## Próxima etapa

O documento é um contrato próprio para a futura importação de futebol; não é
compatível com o importador atual de `countries.json`. A integração com
PostgreSQL, geração dos fatos de Algozes e exposição na API são etapas futuras.
Os arquivos normalizados são ignorados pelo Git para evitar commits acidentais
de grandes saídas; os TXT originais podem ser versionados como referência.
