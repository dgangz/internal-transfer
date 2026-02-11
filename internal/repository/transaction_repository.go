package repository

import (
	"database/sql"
	"fmt"

	"github.com/shopspring/decimal"
)

// TransactionRepository handles transaction-related database operations
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new TransactionRepository
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// CreateTransaction creates a new transaction record
func (r *TransactionRepository) CreateTransaction(tx *sql.Tx, sourceAccountID, destinationAccountID int64, amount decimal.Decimal) error {
	query := `
		INSERT INTO transactions (source_account_id, destination_account_id, amount)
		VALUES ($1, $2, $3)
	`

	_, err := tx.Exec(query, sourceAccountID, destinationAccountID, amount)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}
