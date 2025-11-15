package postgres

import (
	"context"
	"fmt"
)

func (s *SQLStore) Ping(ctx context.Context) error {
	if err := s.DB.Ping(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	return nil
}
