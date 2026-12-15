package test

import (
	"context"
	"errors"
	"gofund/internal/domain"
	"gofund/internal/service"
	"testing"
	"uuid"

	"github.com/shopspring/decimal"
)

type fakeTrackerRepo struct {
	called bool
	savedReq domain.CreateTransactionRequest
	errToRet error
}

func (f *fakeTrackerRepo) CreateTransaction(ctx context.Context, userID uuid.UUID, req domain.CreateTransactionRequest) (domain.Transaction, error) {
	f.called = true
	f.savedReq = req
	if f.errToRet != nil {
		return domain.Transaction{}, f.errToRet
	}

	return domain.Transaction{
		ID: uuid.New(),
		WalletID: uuid.New(),
		Type: req.Type,
		Amount: req.Amount,
		Category: req.Category,
		Note: req.Note,
	}, nil
}

func (f *fakeTrackerRepo) GetWalletByUserID(ctx context.Context, userID uuid.UUID) (domain.Wallet, error) {
	return domain.Wallet{}, nil
}

func (f *fakeTrackerRepo) ListTransactionsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	return nil, nil
}

func TestTrackerService_CreateTransaction(t *testing.T) {
	validUserID := uuid.New()

	tests := []struct {
		name           string
		userID         uuid.UUID
		req            domain.CreateTransactionRequest
		wantErr        error
		wantRepoCalled bool
	}{
		{
			name:   "gagal jika userID kosong",
			userID: uuid.Nil(),
			req: domain.CreateTransactionRequest{
				Type:     domain.TransactionIncome,
				Amount:   decimal.NewFromInt(50000),
				Category: "gaji",
			},
			wantErr:        domain.ErrInvalidInput,
			wantRepoCalled: false,
		},
		{
			name:   "gagal jika amount 0 atau negatif",
			userID: validUserID,
			req: domain.CreateTransactionRequest{
				Type:     domain.TransactionExpense,
				Amount:   decimal.NewFromInt(-1000),
				Category: "makan",
			},
			wantErr:        domain.ErrInvalidInput,
			wantRepoCalled: false,
		},
		{
			name:   "gagal jika category kosong",
			userID: validUserID,
			req: domain.CreateTransactionRequest{
				Type:     domain.TransactionExpense,
				Amount:   decimal.NewFromInt(10000),
				Category: "   ",
			},
			wantErr:        domain.ErrInvalidInput,
			wantRepoCalled: false,
		},
		{
			name:   "gagal jika type tidak valid",
			userID: validUserID,
			req: domain.CreateTransactionRequest{
				Type:     "transfer",
				Amount:   decimal.NewFromInt(10000),
				Category: "lainnya",
			},
			wantErr:        domain.ErrTransactionType,
			wantRepoCalled: false,
		},
		{
			name:   "sukses jika input valid",
			userID: validUserID,
			req: domain.CreateTransactionRequest{
				Type:     domain.TransactionIncome,
				Amount:   decimal.NewFromInt(100000),
				Category: "  gaji  ",
				Note:     "  bonus  ",
			},
			wantErr:        nil,
			wantRepoCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeTrackerRepo{}
			svc := service.NewTrackerService(repo)

			tx, err := svc.CreateTransaction(context.Background(), tt.userID, tt.req)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}

			if repo.called != tt.wantRepoCalled {
				t.Errorf("repo.called = %v, want %v", repo.called, tt.wantRepoCalled)
			}

			if tt.wantErr == nil {
				if tx.Category != "gaji" || tx.Note != "bonus" {
					t.Errorf("expected trimmed category/note, got category=%q note=%q", tx.Category, tx.Note)
				}
			}
		})
	}
}

