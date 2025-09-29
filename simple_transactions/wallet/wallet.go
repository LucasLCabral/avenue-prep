package wallet

import (
	"fmt"
	"github.com/LucasLCabral/avenue-prep/simple_transactions/models"
)

func ProcessTransactions(transactions []models.Transaction) (map[string]models.Money, error) {
	balances := make(map[string]models.Money)

	for _, t := range transactions {
		switch t.Type {
		case "deposit":
			balances[t.UserID] += t.Amount

		case "withdraw":
			if balances[t.UserID] < t.Amount {
				return nil, fmt.Errorf("insufficient balance for user %s", t.UserID)
			}
			balances[t.UserID] -= t.Amount

		default:
			return nil, fmt.Errorf("invalid transaction type: %s", t.Type)
		}
	}

	return balances, nil
}


