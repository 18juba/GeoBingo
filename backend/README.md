# Configuração do Ambiente

## 1. Criar o arquivo `.env`

Crie um arquivo `.env` na raiz do backend e baseie-se no `.env.example`.

## 2. Instalar e rodar o Redis (opcional)

O Redis é utilizado apenas como cache. Se ele não estiver configurado ou disponível,
a API continua funcionando normalmente consultando o PostgreSQL.

Utilize o comando abaixo:

```bash
docker run -d --name redis -p 6379:6379 redis
```

## 3. Popular a tabela de países

Utilize este comando para ler o arquivo `countries.json` e popular a tabela de países:

```bash
go run main.go -seed
```

## 4. Gerar o Tabuleiro de Amanhã

```bash
go run main.go -generate-next-board
```

## 5. Gerar o Tabuleiro para uma Data Específica

```bash
go run main.go -generate-board=2026-08-25
```

## 6. Iniciar o Servidor HTTP

```bash
go run main.go -serve
```

---

## Exemplo de Execução Inicial Completa

Para preparar o ambiente, popular os dados e subir a API pela primeira vez:

```bash
# 1. Suba o Redis via Docker
docker run -d --name redis -p 6379:6379 redis

# 2. Popule os dados iniciais dos países
go run main.go -seed

# 3. Gere o próximo tabuleiro
go run main.go -generate-next-board

# 4. Suba o servidor da API
go run main.go -serve
```
