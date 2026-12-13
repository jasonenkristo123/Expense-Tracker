package service

import (
	"context"
	"fmt"
	"gofund/internal/domain"
	"gofund/internal/validator"
	"strings"
	"uuid"
)


type TrackerRepos interface {
	CreateTransaction(ctx context.Context, userID uuid.UUID, req domain.CreateTransactionRequest) (domain.Transaction, error)
	GetWalletByUserID(ctx context.Context, userID uuid.UUID) (domain.Wallet, error)
	ListTransactionsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error)

}

type TrackerService struct {
	repo TrackerRepos
}

func newTrackerService(repo TrackerRepos) *TrackerService {
	return &TrackerService{
		repo: repo,
	}
}

func (s *TrackerService) CreateTransaction(ctx context.Context, userID uuid.UUID, req domain.CreateTransactionRequest) (domain.Transaction, error) {
	userid := strings.TrimSpace(userID.String())
	category := strings.TrimSpace(req.Category)
	note := strings.TrimSpace(req.Note)

	if userid == "" {
		return domain.Transaction{}, fmt.Errorf("%w: user id is required", domain.ErrInvalidInput)
	}

	if !req.Amount.IsPositive() {
		return domain.Transaction{}, fmt.Errorf("%w: amount should be greated than 0", domain.ErrInvalidInput)
	}

	if category == "" {
		return domain.Transaction{}, fmt.Errorf("%w: category is required", domain.ErrInvalidInput)
	}

	if !validator.IsTransactionTypeValid(string(req.Type)) {
		return domain.Transaction{}, fmt.Errorf("%w: type is not valid", domain.ErrInvalidInput)
	}

	request := domain.CreateTransactionRequest{
		Type: req.Type,
		Amount: req.Amount,
		Category: category,
		Note: note,
	}

	transaction, err := s.repo.CreateTransaction(
		ctx, 
		userID,
		request,
	)

	if err != nil {
		return domain.Transaction{}, fmt.Errorf("%w: failed to create transaction", err)
	}

	return transaction, nil
}

func (s *TrackerService) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (domain.Wallet, error) {
	userid := strings.TrimSpace(userID.String())

	if userid == "" {
		return domain.Wallet{}, fmt.Errorf("%w: user id is required", domain.ErrInvalidInput)
	}

	wallet, err := s.repo.GetWalletByUserID(ctx, userID)
	if err != nil {
		return domain.Wallet{}, fmt.Errorf("%w: failed to get wallet", err)
	}

	return wallet, nil
}

func (s *TrackerService) ListTransactionsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	userid := strings.TrimSpace(userID.String())

	if userid == "" {
		return nil, fmt.Errorf("%w: user id is required", domain.ErrInvalidInput)
	}

	transactions, err := s.repo.ListTransactionsByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to list transactions", err)
	}

	return transactions, nil
}
