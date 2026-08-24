Crie um arquivo `.env` na raiz do projeto e baseie-se no `.env.example`.

## 2. Iniciar Todo o Ambiente

Este comando sobe o Banco de Dados, o Redis e a API automaticamente em segundo plano.

```bash
docker compose up -d --build
```

## 3. Popular a tabela de países (Seed)

Com o ambiente rodando, utilize este comando para ler o arquivo `countries.json` e popular a tabela de países dentro do container:

```bash
docker compose exec backend ./geobingo-api -seed
```

## 4. Gerar o Tabuleiro de Amanhã

```bash
docker compose exec backend ./geobingo-api -generate-next-board
```

## 5. Gerar o Tabuleiro para uma Data Específica

```bash
docker compose exec backend ./geobingo-api -generate-board=2026-08-25
```

## 6. Ver os Logs do Servidor HTTP

Você pode acompanhar os logs e as requisições com:

```bash
docker compose logs -f backend
```

---

## Exemplo de Execução Inicial Completa

Para preparar o ambiente do zero, popular os dados e testar pela primeira vez:

```bash
# 1. Suba todo o ambiente e construa a imagem da API
docker compose up -d --build

# 2. Popule os dados iniciais dos países
docker compose exec backend ./geobingo-api -seed

# 3. Gere o próximo tabuleiro diário
docker compose exec backend ./geobingo-api -generate-next-board

# 4. Acompanhe os logs para verificar se está tudo OK
docker compose logs -f backend
```

---

## Reset Completo do Ambiente

Caso precise apagar todo o banco de dados e recomeçar do zero (útil para limpar tabelas e volumes antigos):

```bash
docker compose down -v
```