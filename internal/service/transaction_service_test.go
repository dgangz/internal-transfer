package service

import (
	"database/sql"
	"testing"

	"internal-ltransfer/internal/models"
	"internal-ltransfer/internal/repository"

	"github.com/shopspring/decimal"
)

// These are integration tests that require a running PostgreSQL database
// Run with: go test ./internal/service -v

func setupTestDB(t *testing.T) *sql.DB {
	// This would connect to a test database
	// For actual testing, you'd use a test database or docker container
	t.Skip("Integration test - requires PostgreSQL database")
	return nil
}

func TestProcessTransaction_Success(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	transactionService := NewTransactionService(db, accountRepo, transactionRepo)

	// Create test accounts
	accountRepo.CreateAccount(1, decimal.NewFromFloat(1000))
	accountRepo.CreateAccount(2, decimal.NewFromFloat(500))

	// Process transaction
	req := models.CreateTransactionRequest{
		SourceAccountID:      1,
		DestinationAccountID: 2,
		Amount:               "100.50",
	}

	err := transactionService.ProcessTransaction(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify balances
	acc1, _ := accountRepo.GetAccount(1)
	acc2, _ := accountRepo.GetAccount(2)

	expectedAcc1 := decimal.NewFromFloat(899.50)
	expectedAcc2 := decimal.NewFromFloat(600.50)

	if !acc1.Balance.Equal(expectedAcc1) {
		t.Errorf("Expected account 1 balance %v, got %v", expectedAcc1, acc1.Balance)
	}

	if !acc2.Balance.Equal(expectedAcc2) {
		t.Errorf("Expected account 2 balance %v, got %v", expectedAcc2, acc2.Balance)
	}
}

func TestProcessTransaction_InsufficientBalance(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	transactionService := NewTransactionService(db, accountRepo, transactionRepo)

	// Create test accounts
	accountRepo.CreateAccount(1, decimal.NewFromFloat(50))
	accountRepo.CreateAccount(2, decimal.NewFromFloat(100))

	// Attempt transaction with insufficient balance
	req := models.CreateTransactionRequest{
		SourceAccountID:      1,
		DestinationAccountID: 2,
		Amount:               "100.00",
	}

	err := transactionService.ProcessTransaction(req)
	if err == nil {
		t.Fatal("Expected error for insufficient balance, got nil")
	}
}

func TestProcessTransaction_InvalidAmount(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	transactionService := NewTransactionService(db, accountRepo, transactionRepo)

	tests := []struct {
		name   string
		amount string
	}{
		{"Negative amount", "-100.00"},
		{"Zero amount", "0"},
		{"Invalid format", "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := models.CreateTransactionRequest{
				SourceAccountID:      1,
				DestinationAccountID: 2,
				Amount:               tt.amount,
			}

			err := transactionService.ProcessTransaction(req)
			if err == nil {
				t.Errorf("Expected error for %s, got nil", tt.name)
			}
		})
	}
}
