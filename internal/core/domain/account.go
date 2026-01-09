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
	Balance   int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAccount(id, owner string) *Account {
	return &Account{
		ID:        id,
		OwnerName: owner,
		Balance:   0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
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
