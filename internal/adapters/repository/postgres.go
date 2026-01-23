package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/tClimentSngular/titan-ledger/internal/core/domain"
)

//go:embed sql/init.sql
var initSchema string

type PostgresRepository struct {
	db *sql.DB
}

// Conecta a la BBDD y crea las tablas si no existe
func NewPostgresRepository(connString string) (*PostgresRepository, error) {
	// 1 Abrimos la conexión. No conecta realmente, solo valida los argumentos
	db, err := sql.Open("pgx", connString)
	if err != nil {
		return nil, fmt.Errorf("unable to setup database: %v", err)
	}

	// 2 Verificamos la conexión real
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("unable to connect to database: %v", err)
	}

	// 3 Ejecutamos la migración (crear tabla)
	if _, err := db.Exec(initSchema); err != nil {
		return nil, fmt.Errorf("failed to aply schema: %v", err)
	}

	return &PostgresRepository{
		db: db,
	}, nil
}

func (r *PostgresRepository) Save(ctx context.Context, account domain.Account) error {
	query := `
		INSERT INTO accounts (id, owner_name, balance, updated_at) 
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (id) DO UPDATE 
		SET balance = EXCLUDED.balance,
		    owner_name = EXCLUDED.owner_name,
		    updated_at = NOW();
	`

	_, err := r.db.ExecContext(ctx, query, account.ID, account.OwnerName, account.Balance)

	if err != nil {
		return fmt.Errorf("failed to insert account: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	query := `SELECT id, owner_name, balance FROM accounts WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)

	var account domain.Account
	err := row.Scan(&account.ID, &account.OwnerName, &account.Balance)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("account not found")
		}
		return nil, fmt.Errorf("failed to find account: %w", err)
	}
	return &account, nil
}
