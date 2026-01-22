package ports

import (
	"context"

	"github.com/tClimentSngular/titan-ledger/internal/core/domain"
)

type AccountRepository interface {
	Save(ctx context.Context, account domain.Account) error
	GetByID(ctx context.Context, id string) (*domain.Account, error)
}

type AccountService interface {
	CreateAccount(ctx context.Context, id, owner string) (*domain.Account, error)
	GetAccount(ctx context.Context, id string) (*domain.Account, error)
	Deposit(ctx context.Context, id string, amount int64) error
	Withdraw(ctx context.Context, id string, amount int64) error
}
