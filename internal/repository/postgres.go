package repository

import (
	"context"
	"database/sql"
	"errors"
	"gofund/internal/domain"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresRepo struct {
	db *sql.DB
}

func NewPostgresRepo(db *sql.DB) *PostgresRepo {
	return &PostgresRepo{
		db: db,
	}
}

func (r *PostgresRepo) CreateUserWithWallet(ctx context.Context, username, passwordHash string) (domain.User, domain.Wallet, error) {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	defer tx.Rollback()

	var user domain.User
	var userIDStr string

	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (username, password)
		VALUES ($1, $2)
		RETURNING id, username, password, created_at, updated_at
	`, username, passwordHash).Scan(
		&userIDStr, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.Wallet{}, domain.ErrUserAlreadyExists
		}
		return domain.User{}, domain.Wallet{}, err
	}

	if user.ID, err = uuid.Parse(userIDStr); err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	var walletIDStr, walletUserIDStr string
	var wallet domain.Wallet

	err = tx.QueryRowContext(ctx, `
		INSERT INTO wallets (user_id)
		VALUES ($1)
		RETURNING id, user_id, balance, created_at, updated_at
	`, user.ID).Scan(
		&walletIDStr, &walletUserIDStr, &wallet.Balance, &wallet.CreatedAt, &wallet.UpdatedAt,
	)

	if err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	if wallet.ID, err = uuid.Parse(walletIDStr); err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	wallet.UserID = user.ID

	if err := tx.Commit(); err != nil {
		return domain.User{}, domain.Wallet{}, err
	}

	return user, wallet, nil

}

func (r *PostgresRepo) GetUserByID(ctx context.Context, userID string) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRowContext(ctx, `
		SELECT id, username, password, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID).Scan(
		&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	
	return user, err
}

func (r *PostgresRepo) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRowContext(ctx, `
		SELECT id, username, password, created_at, updated_at
		FROM users 
		WHERE username = $1
	`, username).Scan(
		&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}

	return user, err
}

func (r *PostgresRepo) SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at) 
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)

	return err
}

func (r *PostgresRepo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	var rt domain.RefreshToken

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt, &rt.Revoked, &rt.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrInvalidToken
	}

	return rt, err
}

func (r *PostgresRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET revoked = TRUE
		WHERE token_hash = $1 AND revoked = FALSE
	`, tokenHash)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return domain.ErrInvalidToken
	}

	return nil
}

func (r *PostgresRepo) RotateRefreshToken(ctx context.Context, oldTokenHash, userID, newTokenHash string, newExpiresAt time.Time) error {
	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE refresh_tokens
		SET revoked = TRUE
		WHERE token_hash = $1 AND revoked = FALSE
	`, oldTokenHash)

	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return domain.ErrInvalidToken
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, newTokenHash, newExpiresAt)

	if err != nil {
		return err
	}

	return tx.Commit()
}