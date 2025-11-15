package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

type SQLStore struct {
	DB *pgxpool.Pool
	*gen.Queries
}

func NewSQLStore(db *pgxpool.Pool) *SQLStore {
	return &SQLStore{DB: db, Queries: gen.New(db)}
}
