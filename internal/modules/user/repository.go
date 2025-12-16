package user

import (
	"context"
	"database/sql"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) Create(ctx context.Context, u *User) error {
	_ = ctx
	_ = u
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*User, error) {
	_ = ctx
	_ = id
	return &User{}, nil
}

