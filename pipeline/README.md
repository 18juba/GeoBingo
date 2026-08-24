Pipeline responsável por baixar os dados de países da REST Countries e gerar o dataset utilizado pelo jogo.

## Pré-requisitos

* Python 3 instalado
* Uma API key da REST Countries

## Configuração

Crie um ambiente virtual:

```bash
python -m venv .venv
```

Ative o ambiente virtual no Windows:

```bash
.venv\Scripts\activate
```

Instale as dependências:

```bash
pip install -r requirements.txt
```

Crie um arquivo `.env` na raiz do projeto:

```env
REST_COUNTRIES_API_KEY=sua_api_key
```

## Executando o pipeline

Execute o pipeline com:

```bash
python -m src.main
```

O script irá:

1. Buscar os dados da REST Countries.
2. Salvar os dados originais em `data/raw/countries.json`.
3. Processar e normalizar os dados.
4. Salvar o resultado em `data/processed/countries.json`.

## Inspecionando os dados

Para analisar a estrutura e qualidade do dataset:

```bash
python -m src.inspect
```

O relatório será salvo em:

```text
data/inspect.json
```