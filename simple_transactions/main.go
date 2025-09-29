package main

import (
	"fmt"

	"github.com/LucasLCabral/avenue-prep/simple_transactions/models"
	"github.com/LucasLCabral/avenue-prep/simple_transactions/wallet"
)

func main() {
	transactions := []models.Transaction{
		{UserID: "user1", Type: models.Credit, Amount: models.NewMoney(150.00)},	
		{UserID: "user1", Type: models.Debit, Amount: models.NewMoney(50.00)},
		{UserID: "user2", Type: models.Credit, Amount: models.NewMoney(200.00)},
	}

	balance, err := wallet.ProcessTransactions(transactions)
	if err != nil {
		panic(err)
	}
	for user, amount := range balance {
		fmt.Printf("User: %s Balance: %s\n", user, amount)
	}
}
