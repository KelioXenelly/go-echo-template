package health

import (
	"context"
	"errors"

	"github.com/jmoiron/sqlx"
)

type Repository interface {
	CheckDB(ctx context.Context) error
}

type repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CheckDB(ctx context.Context) error {
	if r.db == nil {
		return errors.New("database is not initialized")
	}
	var result int
	return r.db.GetContext(ctx, &result, "SELECT 1")
}
