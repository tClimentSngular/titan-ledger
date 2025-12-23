package domain

import (
	"errors"
	"time"
)

var ErrInsufficientFounds = errors.New("insufficient founds")

type Account struct {
	ID        string
	OwnerName string
	Balance   float64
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

func (a *Account) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	a.Balance += amount
	a.UpdatedAt = time.Now()
	return nil
}

func (a *Account) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if a.Balance < amount {
		return ErrInsufficientFounds
	}
	a.Balance -= amount
	a.UpdatedAt = time.Now()
	return nil
}
