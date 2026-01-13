package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tClimentSngular/titan-ledger/internal/adapters/repository"
	"github.com/tClimentSngular/titan-ledger/internal/core/services"
)

func main() {
	// 1 - Inicialización de los adaptadores
	repo := repository.NewMemAccountRepository()

	// 2 - Inyección de dependencias - Cabelado. Le pasamos el repo que hemos definido
	accountService := services.NewAccountService(repo)

	// 3 - Ejecutamos un caso de uso
	ctx := context.Background()
	fmt.Println("Iniciando Titan Ledger...")

	// Creamos una cuenta
	newAcc, err := accountService.CreateAccount(ctx, "123", "Yo Mismo")
	if err != nil {
		log.Fatalf("Error creando la cuenta: %v", err)
	}
	fmt.Printf("Cuenta creada: ID=%s, Balance=%d\n", newAcc.ID, newAcc.Balance)

	// Hacemos un depósito
	err = accountService.Deposit(ctx, "123", 10000)
	if err != nil {
		log.Fatalf("Error depositando: %v", err)
	}
	fmt.Println("Depósito de 100,00 realizado")

	// Hacemos un reintegro
	err = accountService.Withdraw(ctx, "123", 4000)
	if err != nil {
		log.Fatalf("Error retirando: %v", err)
	}
	fmt.Println("Reintegro de 40,00 realizado.")

	// Consultamos el saldo
	account, err := accountService.GetAccount(ctx, "123")
	if err != nil {
		log.Fatalf("Error consultando la cuenta: %v", err)
	}
	fmt.Printf("\nESTADO FINAL: \n")
	fmt.Printf("ID: %s\n", account.ID)
	fmt.Printf("Owner: %s\n", account.OwnerName)
	fmt.Printf("Balance: %d(Céntimos)\n", account.Balance)

}
