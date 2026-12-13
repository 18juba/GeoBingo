package gameplay

import "github.com/jackc/pgx/v5/pgxpool"

type AnswerNormalizer interface {
	NormalizeAnswer(string, string) (string, error)
}
type PostgresRepository struct {
	db         *pgxpool.Pool
	normalizer AnswerNormalizer
}

func NewPostgresRepository(db *pgxpool.Pool, normalizer AnswerNormalizer) *PostgresRepository {
	return &PostgresRepository{db: db, normalizer: normalizer}
}
