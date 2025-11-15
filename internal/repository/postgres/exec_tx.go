package postgres

import (
	"context"

	"github.com/m1ll3r1337/AvitoPRService/internal/repository/sqlc/gen"
)

func (s *SQLStore) execTx(ctx context.Context, fn func(*gen.Queries) error) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	q := gen.New(tx)
	err = fn(q)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
