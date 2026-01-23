package domain

import "errors"

var (
	// Errores de Entidad (Validaciones lógicas)
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be positive")
	ErrAccountIDEmpty    = errors.New("account ID cannot be empty")
	ErrOwnerNameEmpty    = errors.New("owner name cannot be empty")

	// Errores de Infraestructura/Repositorio (Estado de datos)
	ErrNotFound = errors.New("record not found")
)
