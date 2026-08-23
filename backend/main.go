package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env não encontrado, usando variáveis de ambiente do sistema")
	}

	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	rdb := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASS"),
		DB:       redisDB,
	})
	defer rdb.Close()

	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Erro no Redis: %v", err)
	}
	fmt.Println("Redis Conectado")

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("A variável DATABASE_URL não foi definida")
	}

	dbpool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Falha ao criar o pool de conexão: %v", err)
	}
	defer dbpool.Close()

	if err := dbpool.Ping(ctx); err != nil {
		log.Fatalf("Erro no Postgres: %v", err)
	}
	fmt.Println("PostgreSQL Conectado")
}
