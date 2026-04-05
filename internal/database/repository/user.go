package repository

import (
	"context"
	"database/sql"
	"booking-service/internal/http/api"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, email, passwordHash, role string) (*api.User, error) {
	query := `
		INSERT INTO users (email, password_hash, role) 
		VALUES ($1, $2, $3) 
		RETURNING id, email, role, created_at`
	
	var u api.User
	err := r.db.QueryRowContext(ctx, query, email, passwordHash, role).Scan(
		&u.Id, &u.Email, &u.Role, &u.CreatedAt,
	)
	return &u, err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (id string, role string, hash string, err error) {
	query := `SELECT id, role, password_hash FROM users WHERE email = $1`
	err = r.db.QueryRowContext(ctx, query, email).Scan(&id, &role, &hash)
	return
}
