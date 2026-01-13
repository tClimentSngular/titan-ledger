package domain

import (
	"errors"
	"time"
)

var (
	ErrInsufficientFounds = errors.New("insufficient founds")
	ErrInvalidAmount      = errors.New("amount must be positive")
)

type Account struct {
	ID        string
	OwnerName string
	Balance   int64 // en céntimos
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAccount(id, owner string) (*Account, error) {
	if id == "" {
		return nil, errors.New("account ID cannot be empty")
	}
	if owner == "" {
		return nil, errors.New("account owner cannot be empty")
	}
	return &Account{
		ID:        id,
		OwnerName: owner,
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (a *Account) Deposit(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	a.Balance += amount
	a.UpdatedAt = time.Now()
	return nil
}

func (a *Account) Withdraw(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if a.Balance < amount {
		return ErrInsufficientFounds
	}
	a.Balance -= amount
	a.UpdatedAt = time.Now()
	return nil
}
