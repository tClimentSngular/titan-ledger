package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/tClimentSngular/titan-ledger/internal/core/domain"
	"github.com/tClimentSngular/titan-ledger/internal/core/services"
)

// Definición del mock para ports.AccountRepository
type MockAccountRepo struct {
	MockSave    func(ctx context.Context, account domain.Account) error
	MockGetByID func(ctx context.Context, id string) (*domain.Account, error)
}

func (m *MockAccountRepo) Save(ctx context.Context, account domain.Account) error {
	if m.MockSave != nil {
		return m.MockSave(ctx, account)
	}
	return nil
}

func (m *MockAccountRepo) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	if m.MockGetByID != nil {
		return m.MockGetByID(ctx, id)
	}
	return nil, nil
}

// Definición de los tests
func TestAccountService_Withdraw(t *testing.T) {
	ctx := context.Background()

	t.Run("Success_Withdrawal", func(t *testing.T) {

		// Preparamos el mock
		mockRepo := &MockAccountRepo{
			MockGetByID: func(ctx context.Context, id string) (*domain.Account, error) {
				// Devolvemos saldo suficiente
				return &domain.Account{
					ID:      "acc-123",
					Balance: 1000,
				}, nil
			},
			MockSave: func(ctx context.Context, account domain.Account) error {
				// verificamos que lo que se intenta guardar es correcto
				if account.Balance != 800 {
					t.Errorf("Expected balance to be 800, got %d", account.Balance)
				}
				return nil
			},
		}

		// Instanciamos el servicio inyectándole el mock
		service := services.NewAccountService(mockRepo)

		// Ejecutamos el servicio
		err := service.Withdraw(ctx, "acc-123", 200)

		// validamos
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("Error_InsufficientFounds", func(t *testing.T) {
		mockRepo := &MockAccountRepo{
			MockGetByID: func(ctx context.Context, id string) (*domain.Account, error) {
				return &domain.Account{
					ID:      "acc-123",
					Balance: 100,
				}, nil
			},
			MockSave: func(ctx context.Context, account domain.Account) error {
				t.Fatal("Save should NOT be called when funds are insufficients")
				return nil
			},
		}

		service := services.NewAccountService(mockRepo)

		err := service.Withdraw(ctx, "acc-123", 500)

		// Comprobamos que sea error de Dominio
		if !errors.Is(err, domain.ErrInsufficientFunds) {
			t.Errorf("expected ErrInsufficientFunds, go %v", err)
		}
	})

	t.Run("Error_RepositoryFails", func(t *testing.T) {
		mockRepo := &MockAccountRepo{
			MockGetByID: func(ctx context.Context, id string) (*domain.Account, error) {
				//Simulamos un error en la bbdd
				return nil, errors.New("bd, down")
			},
		}

		service := services.NewAccountService(mockRepo)
		err := service.Withdraw(ctx, "acc-123", 100)

		if err == nil {
			t.Fatal("expected error from repository, got nil")
		}
	})
}
