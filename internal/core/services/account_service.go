package services

import (
	"context"
	"fmt"

	"github.com/tClimentSngular/titan-ledger/internal/core/domain"
	"github.com/tClimentSngular/titan-ledger/internal/core/ports"
)

type AccountService struct {
	repo ports.AccountRepository
}

func NewAccountService(repo ports.AccountRepository) *AccountService {
	return &AccountService{
		repo: repo,
	}
}

func (s *AccountService) CreateAccount(ctx context.Context, id, owner string) (*domain.Account, error) {
	account, err := domain.NewAccount(id, owner)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Save(ctx, *account); err != nil {
		return nil, fmt.Errorf("could not save account: %w", err)
	}

	return account, nil
}

func (s *AccountService) GetAccount(ctx context.Context, id string) (*domain.Account, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *AccountService) Deposit(ctx context.Context, id string, amount int64) error {
	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := account.Deposit(amount); err != nil {
		return err
	}

	return s.repo.Save(ctx, *account)
}

func (s *AccountService) Withdraw(ctx context.Context, id string, amount int64) error {
	account, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := account.Withdraw(amount); err != nil {
		return err
	}

	return s.repo.Save(ctx, *account)
}
