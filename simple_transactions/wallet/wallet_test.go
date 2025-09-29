package wallet_test

import (
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/LucasLCabral/avenue-prep/simple_transactions/wallet"
    "github.com/LucasLCabral/avenue-prep/simple_transactions/models"
)

func TestProcessTransactions(t *testing.T) {
    tests := []struct {
        name        string
        transactions []models.Transaction
        expected    map[string]float64
        wantErr     bool
    }{
        {
            name: "simple deposit",
            transactions: []models.Transaction{
                {UserID: "u1", Type: "deposit", Amount: 100},
            },
            expected: map[string]float64{"u1": 100},
            wantErr:  false,
        },
        {
            name: "withdraw with enough balance",
            transactions: []models.Transaction{
                {UserID: "u1", Type: "deposit", Amount: 200},
                {UserID: "u1", Type: "withdraw", Amount: 50},
            },
            expected: map[string]float64{"u1": 150},
            wantErr:  false,
        },
        {
            name: "withdraw with insufficient balance",
            transactions: []models.Transaction{
                {UserID: "u1", Type: "withdraw", Amount: 50},
            },
            expected: nil,
            wantErr:  true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := wallet.ProcessTransactions(tt.transactions)

            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expected, got)
            }
        })
    }
}
