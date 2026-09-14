Crie um arquivo `.env` na raiz do projeto e baseie-se no `.env.example`.

## 2. Iniciar Todo o Ambiente

Este comando sobe o Banco de Dados, o Redis e a API automaticamente em segundo plano.

```bash
docker compose up -d --build
```

## 3. Executar as migrations

As migrations não são executadas automaticamente pelo backend. Depois de subir o ambiente, aplique-as manualmente pelo CLI dentro do container:

```bash
docker compose exec backend ./geobingo-migrate up
```

Para consultar o estado atual:

```bash
docker compose exec backend ./geobingo-migrate status
docker compose exec backend ./geobingo-migrate version
```

Para visualizar todos os comandos disponíveis:

```bash
docker compose exec backend ./geobingo-migrate help
docker compose exec backend ./geobingo-migrate "?"
```

Se o container do backend não estiver rodando, use:

```bash
docker compose run --rm backend ./geobingo-migrate up
```

Outros comandos disponíveis incluem down, down 1, down all, steps, goto, force e drop. Tenha cuidado com os comandos que revertem ou descartam migrations.

## 4. Popular a tabela de países (Seed)

Com o ambiente rodando, utilize este comando para ler o arquivo `countries.json` e popular a tabela de países dentro do container:

```bash
docker compose exec backend ./geobingo-api -seed
```

## 5. Gerar o Tabuleiro de Amanhã

```bash
docker compose exec backend ./geobingo-api -generate-next-board
```

## 6. Gerar o Tabuleiro para uma Data Específica

```bash
docker compose exec backend ./geobingo-api -generate-board=2026-08-25
```

## 7. Ver os Logs do Servidor HTTP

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

# 2. Aplique as migrations do banco
docker compose exec backend ./geobingo-migrate up

# 3. Popule os dados iniciais dos países
docker compose exec backend ./geobingo-api -seed

# 4. Gere o próximo tabuleiro diário
docker compose exec backend ./geobingo-api -generate-next-board

# 5. Acompanhe os logs para verificar se está tudo OK
docker compose logs -f backend
```

---

## Reset Completo do Ambiente

Caso precise apagar todo o banco de dados e recomeçar do zero (útil para limpar tabelas e volumes antigos):

```bash
docker compose down -v
```
