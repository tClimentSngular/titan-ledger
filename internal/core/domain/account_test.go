package domain

import (
	"errors"
	"testing"
)

func TestAccount_Withdraw(t *testing.T) {
	// Tabla de pruebas
	tests := []struct {
		name            string
		initialBalance  int64
		withdrawAmount  int64
		expectedError   error
		expectedBalance int64
	}{
		{
			name:            "Success_ValidWithdrawal",
			initialBalance:  1000,
			withdrawAmount:  200,
			expectedError:   nil,
			expectedBalance: 800,
		},
		{
			name:            "Error_InsufficientFunds",
			initialBalance:  500,
			withdrawAmount:  1000,
			expectedError:   ErrInsufficientFunds,
			expectedBalance: 500,
		},
		{
			name:            "Error_NegativeAmount",
			initialBalance:  1000,
			withdrawAmount:  -50,
			expectedError:   ErrInvalidAmount,
			expectedBalance: 1000,
		},
		{
			name:            "Error_ZeroAmount",
			initialBalance:  1000,
			withdrawAmount:  0,
			expectedError:   ErrInvalidAmount,
			expectedBalance: 1000,
		},
	}

	// Bucle de pruebas
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Se crea la cuenta para el test
			account := Account{
				ID:      "test-id",
				Balance: tt.initialBalance,
			}

			// Se ejecuta la prueba
			err := account.Withdraw(tt.withdrawAmount)

			// Verificamos si el error es el tipo esperado(nos abstraemos del mensaje)
			if !errors.Is(err, tt.expectedError) {
				t.Errorf("Expected error %v, got %v", tt.expectedError, err)
			}

			//Verificamos el saldo
			if account.Balance != tt.expectedBalance {
				t.Errorf("Expected balance %d, got %d", tt.expectedBalance, account.Balance)
			}
		})
	}
}
