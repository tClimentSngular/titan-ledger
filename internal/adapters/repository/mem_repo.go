package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/tClimentSngular/titan-ledger/internal/core/domain"
)

type MemAccountRepository struct {
	data map[string]domain.Account
	mu   sync.RWMutex //Para gestionar la concurrencia
}

func NewMemAccountRepository() *MemAccountRepository {
	return &MemAccountRepository{
		data: make(map[string]domain.Account),
	}
}

func (r *MemAccountRepository) Save(ctx context.Context, account domain.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.data[account.ID] = account
	return nil
}

func (r *MemAccountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	account, exist := r.data[id]
	if !exist {
		return nil, errors.New("account not found")
	}
	return &account, nil
}
