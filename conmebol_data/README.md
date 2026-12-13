# CONMEBOL Data

Esteira Python independente e **offline** para normalizar os arquivos Football.TXT
da Libertadores e da Sul-Americana, de **2012 a 2026**, em `conmebol.json`.
Usa somente a biblioteca padrão do Python **3.11+**. Não acessa banco, não baixa
resultados e não altera o backend, `brasileirao_data` ou as regras da Série B.

## Preparar os arquivos

Baixe os TXT de [OpenFootball / south-america / copa-libertadores](https://github.com/openfootball/south-america/tree/master/copa-libertadores).
Apesar do nome da pasta da fonte, ela contém ambas as competições.

Coloque os arquivos UTF-8 em `data/raw/`, preservando os nomes:

```text
data/raw/
  2012_copal.txt
  2012_copas.txt
  ...
  2025_copal.txt
  2025_copas.txt
  2026_copal.txt
```

`copal` é Libertadores; `copas`, Sul-Americana. Um arquivo ausente, incluindo
`2026_copas.txt`, é registrado como `coverage=missing`, sem partidas artificiais.
Quando chegar, basta colocá-lo na pasta e executar novamente. Existem 30
combinações possíveis de ano + competição nesse intervalo, não necessariamente
30 campeonatos com dados completos. Subpastas são aceitas; arquivos duplicados
para a mesma edição/competição são rejeitados.

Uma pasta vazia gera erro e preserva o JSON anterior. Não coloque arquivos do
Brasileirão ou outros TXT nessa pasta. O leitor é estrito para as variantes
observadas nessa fonte, não um parser universal de Football.TXT.

## Executar

Dentro de `conmebol_data`, no Windows:

```powershell
python -m src.main
```

No Linux/macOS:

```bash
python3 -m src.main
```

A saída padrão é `data/processed/conmebol.json`. O ambiente virtual é opcional:

```powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m src.main
```

Sem dependências externas, não é necessário `pip install`. O `pyproject.toml`
descreve o projeto e permite instalação opcional; ele não substitui o `venv`.

Opções de entrada, saída, cadastro e intervalo:

```powershell
python -m src.main --input data/raw --output data/processed/conmebol.json --start-year 2012 --end-year 2026 --clubs src/clubs.json
```

Os caminhos padrão são relativos ao projeto; caminhos informados nas opções
são relativos à pasta de execução. A saída é validada antes de substituir
atomicamente o arquivo anterior. Falhas de leitura, formato, aliases ou validação
encerram com código 1. O programa não ignora linhas desconhecidas.

Para inspecionar um JSON existente, incluindo integridade e avisos:

```powershell
python -m src.inspect data/processed/conmebol.json
```

## Regra de vitória

O objetivo é **vencer uma partida contra**, em qualquer uma das duas competições.
Não se calcula classificado, campeão, agregado ou quem eliminou quem.

| Situação | Comportamento |
|---|---|
| Vitória no tempo regulamentar | Conta como vitória |
| Vitória no placar após prorrogação | Conta como vitória |
| Empate e vitória nos pênaltis | Não é vitória no placar; disputa registrada separadamente |
| Vitória no placar e derrota nos pênaltis pelo agregado | A vitória na partida continua contando |
| Cada clube vence um jogo de ida/volta | Ambos têm uma vitória contra o outro |
| Administrativo (`awarded`) | Placar preservado, mas não conta como vitória do jogo |
| Pendente/adiada/cancelada | Sem vencedor ou vitória presumida |
| Notação suspeita | Preservada para revisão e excluída das vitórias elegíveis |

O consumidor deve usar **`counts_as_win`** para selecionar vitórias elegíveis e
`winner_club_id` para identificar o vencedor. Somente testar se o vencedor não
é nulo incluiria resultados administrativos e linhas que exigem revisão.

## Estrutura do JSON

```text
metadata    versão do esquema, regra, período, licença, fontes e hashes
clubs       IDs, nomes, país e aliases explícitos
seasons     cobertura e contagens por ano + competição
matches     partidas, fases, períodos, vencedores, revisão e origem
```

Cada partida contém `competition`, `season`, `stage`, `date`, `time`,
`home_club_id`, `away_club_id`, `status`, `score`, `winner_club_id`,
`penalty_winner_club_id`, `counts_as_win`, `quality_issues` e `source`.

`stage` preserva o cabeçalho da fonte e normaliza a fase, grupo, rodada e
matchday quando disponíveis. Reconhece os grupos `Group` e `Gruppe`,
preliminares, playoffs, oitavas, quartas, semifinais e final. Não inventa grupos
quando a fonte organiza a fase inteira somente por matchday.

### Placares

| Campo de `score` | Significado |
|---|---|
| `full_time` | Placar final da partida, incluindo eventual prorrogação, sem pênaltis |
| `regulation_time` | Placar ao fim do tempo regulamentar |
| `half_time` | Placar do intervalo, quando informado |
| `after_extra_time` | Placar acumulado após prorrogação conforme a notação da fonte |
| `penalties` | Placar exclusivo da disputa de pênaltis |

Campos ausentes usam `null`, não zero presumido. A notação é interpretada assim:

```text
2-1 (2-0)                     final 2–1, intervalo 2–0
5-4 pen. (1-2, 1-0)           pênaltis 5–4, partida 1–2, intervalo 1–0
4-5 pen. (0-0)                pênaltis 4–5, partida 0–0, intervalo não informado
3-1 a.e.t. (1-1, 0-1)         final 3–1, regulamentar 1–1, intervalo 0–1
4-3 pen. 1-1 a.e.t. (1-1, 1-0) pênaltis 4–3, final/regulamentar 1–1, intervalo 1–0
```

As anotações históricas da fonte não comprovam por si só a duração real da
partida. O parser preserva o que está escrito, sem pesquisar ou reconstruir
resultados por fora. Também não soma pênaltis aos gols de jogo.

Se a notação repetir o placar dos pênaltis como placar de prorrogação diferente
do regulamentar, a partida é marcada para revisão. Isso é uma heurística
conservadora, não uma correção factual: os valores e a linha original permanecem
intactos. Corrija o TXT somente após conferir a informação e rode novamente.

### Cobertura e integridade

- `missing`: arquivo não fornecido.
- `partial`: contagens divergentes/ausentes, partidas pendentes, participantes
  desconhecidos ou partidas que exigem revisão.
- `complete`: contagens de partidas/clubes compatíveis com o cabeçalho e registros
  resolvidos. Partidas explicitamente canceladas são registros resolvidos,
  sem placar; não exigem inventar um resultado para completar a cobertura.

`complete` é uma verificação estrutural do arquivo, **não certifica resultados
oficiais nem atualização da fonte**. Uma edição antiga pode continuar `partial`.
A final da Sul-Americana de 2016, por exemplo, permanece cancelada como no TXT;
nenhum campeão ou vencedor é deduzido desse registro.

`season` é a edição, não o ano civil: 2020 pode ter partidas em 2021. A leitura
considera que os grupos podem ser apresentados separadamente, com datas fora
de ordem entre eles. Datas e horários locais são preservados, sem conversão
presumida para UTC. O dia da semana textual não substitui a data informada.

`N.N.` é um participante ainda desconhecido: fica com `*_club_id=null` e
`*_placeholder="N.N."`, nunca vira um clube fictício. Esses jogos permanecem no
JSON com status pendente/adiado/cancelado.

IDs de partidas conhecidas incluem competição + edição + fase + mandante +
visitante. Alterar placar ou data não altera esses IDs. Jogos entre os mesmos
clubes em grupos e mata-mata têm IDs distintos. Participantes desconhecidos
recebem IDs **provisórios** por fase/ordem; eles mudam quando os clubes forem
identificados e não devem ser usados como identidade permanente no backend.

Cada partida guarda arquivo, linha e texto original em `source`. A metadata
guarda URL e SHA-256 dos bytes de cada arquivo e o hash determinístico do JSON
normalizado, sem relógio ou caminho absoluto da máquina.

## Cadastro de clubes

`src/clubs.json` é explícito. Aliases são identificados por **país + nome** para
não misturar Nacional do Uruguai com Nacional do Paraguai, por exemplo. Os
clubes brasileiros preservam os IDs existentes em `brasileirao_data`; os outros
usam IDs estáveis cadastrados, sem depender do nome encontrado em cada jogo.
Clubes mexicanos presentes nas edições históricas também são preservados.

Um nome novo provoca erro com arquivo e linha. Adicione um alias ao clube
existente ou um novo clube, conforme a identidade real, e execute novamente.
O programa não funde clubes por semelhança de nome. Alterações de nomes
históricos já conhecidos estão cadastradas explicitamente.

O registro é uma cópia independente para este projeto funcionar sozinho;
mudanças futuras de identidade compartilhada devem ser coordenadas com o
cadastro do Brasileirão. Apenas clubes observados nos TXT aparecem na saída.

## Testes

```powershell
python -m unittest discover -s tests -v
```

Os testes obrigatórios usam entradas sintéticas e não dependem de downloads,
JSON gerado, PostgreSQL ou Redis. Para validar também uma pasta real de TXT:

```powershell
$env:TEST_CONMEBOL_RAW_DIR = (Resolve-Path data/raw).Path
python -m unittest discover -s tests -v
```

No Linux/macOS:

```bash
TEST_CONMEBOL_RAW_DIR="$PWD/data/raw" python3 -m unittest discover -s tests -v
```

O JSON processado é ignorado pelo Git e pode ser gerado novamente. Esta etapa
prepara os dados; não adiciona seed ou tema CONMEBOL à API.
