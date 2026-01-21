package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"data-server/internal/domain/entity"
	"data-server/internal/domain/repository"
	"data-server/internal/security"
)

var (
	ErrDuplicateEmail = errors.New("email already exists")
	ErrUserNotFound   = errors.New("user not found")
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	query := `
	INSERT INTO users(email, password) 
	VALUES (?, ?)`
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	hashedPassword, err := security.HashPassword(user.Password)
	if err != nil {
		return err
	}

	result, err := stmt.ExecContext(ctx, user.Email, hashedPassword)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrDuplicateEmail
		}
		return err
	}
	userId, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = userId
	return nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `SELECT id, email, password FROM users WHERE email = ?`
	row := r.db.QueryRowContext(ctx, query, email)

	var user entity.User
	err := row.Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
