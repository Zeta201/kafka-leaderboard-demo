package user

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	DB *pgx.Conn
}

func (r *Repository) Create(ctx context.Context, u *User) error {
	return r.DB.QueryRow(ctx, `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`, u.Name, u.Email).Scan(&u.ID)
}