package repository

import (
	"context"
	"database/sql"
	"errors"
	"gofund/internal/domain"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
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

	user, err := scanUser(tx.QueryRowContext(ctx, `
		INSERT INTO users (username, password)
		VALUES ($1, $2)
		RETURNING id, username, password, created_at, updated_at
	`, username, passwordHash))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.Wallet{}, domain.ErrUserAlreadyExists
		}
		return domain.User{}, domain.Wallet{}, err
	}

	var walletIDStr, walletUserIDStr string
	var wallet domain.Wallet

	err = tx.QueryRowContext(ctx, `
		INSERT INTO wallets (user_id)
		VALUES ($1)	
		RETURNING id, user_id, balance, created_at, updated_at
	`, user.ID.String()).Scan(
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

func scanUser(row *sql.Row) (domain.User, error) {
	var user domain.User
	var idStr string

	err := row.Scan(
		&idStr, &user.Username, &user.Password, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, err
	}

	user.ID, err = uuid.Parse(idStr)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func (r *PostgresRepo) GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	user, err := scanUser(r.db.QueryRowContext(ctx, `
		SELECT id, username, password, created_at, updated_at
		FROM users
		WHERE id = $1
	`, userID.String()))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (r *PostgresRepo) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	user, err := scanUser(r.db.QueryRowContext(ctx, `
		SELECT id, username, password, created_at, updated_at
		FROM users
		WHERE username = $1
	`, username))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}

func (r *PostgresRepo) SaveRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID.String(), tokenHash, expiresAt)

	return err
}

func (r *PostgresRepo) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	var rt domain.RefreshToken
	var idStr, userIDStr string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&idStr, &userIDStr, &rt.TokenHash, &rt.ExpiresAt, &rt.Revoked, &rt.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrInvalidToken
	}
	if err != nil {
		return domain.RefreshToken{}, err
	}

	if rt.ID, err = uuid.Parse(idStr); err != nil {
		return domain.RefreshToken{}, err
	}
	if rt.UserID, err = uuid.Parse(userIDStr); err != nil {
		return domain.RefreshToken{}, err
	}

	return rt, nil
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

func (r *PostgresRepo) RotateRefreshToken(ctx context.Context, oldTokenHash string, userID uuid.UUID, newTokenHash string, newExpiresAt time.Time) error {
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
	`, userID.String(), newTokenHash, newExpiresAt)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepo) CreateTransaction(ctx context.Context, userID uuid.UUID, req domain.CreateTransactionRequest) (domain.Transaction, error) {

	tx, err := r.db.BeginTx(ctx, nil)

	if err != nil {
		return domain.Transaction{}, err
	}

	defer tx.Rollback()

	var walletIDStr string
	var currentBalance decimal.Decimal

	err = tx.QueryRowContext(ctx, `
		SELECT id, balance
		FROM wallets
		WHERE user_id = $1
		FOR UPDATE
	`, userID.String()).Scan(&walletIDStr, &currentBalance)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Transaction{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Transaction{}, err
	}

	walletID, err := uuid.Parse(walletIDStr)

	if err != nil {
		return domain.Transaction{}, err
	}

	var newBalance decimal.Decimal
	switch req.Type {
	case domain.TransactionIncome:
		newBalance = currentBalance.Add(req.Amount)
	case domain.TransactionExpense:
		if currentBalance.LessThan(req.Amount) {
			return domain.Transaction{}, domain.ErrInsufficientBalance
		}

		newBalance = currentBalance.Sub(req.Amount)
	default:
		return domain.Transaction{}, domain.ErrTransactionType
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE wallets
		SET balance = $1, updated_at = NOW()
		WHERE id = $2
	`, newBalance, walletID.String())

	if err != nil {
		return domain.Transaction{}, err
	}

	var transaction domain.Transaction
	var idStr, txWalletIdStr string

	err = tx.QueryRowContext(ctx, `
		INSERT INTO transactions (wallet_id, type, amount, category, note)
		VALUES($1, $2, $3, $4, NULLIF($5, ''))
		RETURNING id, wallet_id, type, amount, category, COALESCE(note, ''), created_at, updated_at
	`, walletID.String(), string(req.Type), req.Amount, req.Category, req.Note).Scan(&idStr, &txWalletIdStr, &transaction.Type, &transaction.Amount, &transaction.Category, &transaction.Note, &transaction.CreatedAt, &transaction.UpdatedAt)

	if err != nil {
		return domain.Transaction{}, err
	}

	if transaction.ID, err = uuid.Parse(idStr); err != nil {
		return domain.Transaction{}, err
	}

	transaction.WalletID = walletID

	if err := tx.Commit(); err != nil {
		return domain.Transaction{}, err
	}

	return transaction, nil
}

func (r *PostgresRepo) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (domain.Wallet, error) {
	var wallet domain.Wallet
	var idWalletStr, userIDStr string

	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, balance, created_at, updated_at
		FROM wallets 
		WHERE user_id = $1
	`, userID.String()).Scan(&idWalletStr, &userIDStr, &wallet.Balance, &wallet.CreatedAt, &wallet.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Wallet{}, domain.ErrNotFound
	}

	if err != nil {
		return domain.Wallet{}, err
	}

	if wallet.ID, err = uuid.Parse(idWalletStr); err != nil {
		return domain.Wallet{}, err
	}

	if wallet.UserID, err = uuid.Parse(userIDStr); err != nil {
		return domain.Wallet{}, err
	}

	return wallet, nil
}

func (r *PostgresRepo) ListTransactionsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, wallet_id, type, amount, category, COALESCE(note, ''), created_at, updated_at
		FROM transactions
		WHERE wallet_id = (
			SELECT id FROM wallets WHERE user_id = $1
		)
		ORDER BY created_at DESC
	`, userID.String())

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := make([]domain.Transaction, 0)

	for rows.Next() {
		var t domain.Transaction
		var idStr, walletIDStr string

		err := rows.Scan(
			&idStr, &walletIDStr, &t.Type, &t.Amount, &t.Category, &t.Note, &t.CreatedAt, &t.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		if t.ID, err = uuid.Parse(idStr); err != nil {
			return nil, err
		}

		if t.WalletID, err = uuid.Parse(walletIDStr); err != nil {
			return nil, err
		}

		transactions = append(transactions, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}
