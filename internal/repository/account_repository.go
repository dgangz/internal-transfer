package repository

import (
	"database/sql"

	"internal-ltransfer/internal/models"

	"github.com/shopspring/decimal"
)

// AccountRepository handles account-related database operations
type AccountRepository struct {
	db *sql.DB
}

// NewAccountRepository creates a new AccountRepository
func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// CreateAccount creates a new account with the given initial balance
func (r *AccountRepository) CreateAccount(accountID int64, initialBalance decimal.Decimal) error {
	if initialBalance.IsNegative() {
		return models.NewInvalidBalanceError("initial balance cannot be negative")
	}

	query := `INSERT INTO accounts (account_id, balance) VALUES ($1, $2)`
	_, err := r.db.Exec(query, accountID, initialBalance)
	if err != nil {
		// Check for unique constraint violation
		if err.Error() == "pq: duplicate key value violates unique constraint \"accounts_pkey\"" {
			return models.NewAccountAlreadyExistsError(accountID)
		}
		return models.NewInternalError("failed to create account", err)
	}

	return nil
}

// GetAccount retrieves an account by its ID
func (r *AccountRepository) GetAccount(accountID int64) (*models.Account, error) {
	query := `SELECT account_id, balance, version FROM accounts WHERE account_id = $1`

	var account models.Account
	err := r.db.QueryRow(query, accountID).Scan(&account.AccountID, &account.Balance, &account.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.NewAccountNotFoundError(accountID)
		}
		return nil, models.NewInternalError("failed to get account", err)
	}

	return &account, nil
}

// GetAccountForUpdate retrieves an account with its version within a transaction
func (r *AccountRepository) GetAccountForUpdate(tx *sql.Tx, accountID int64) (*models.Account, error) {
	query := `SELECT account_id, balance, version FROM accounts WHERE account_id = $1`

	var account models.Account
	err := tx.QueryRow(query, accountID).Scan(&account.AccountID, &account.Balance, &account.Version)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, models.NewAccountNotFoundError(accountID)
		}
		return nil, models.NewInternalError("failed to get account", err)
	}

	return &account, nil
}

// UpdateBalanceOptimistic updates the balance using optimistic locking
func (r *AccountRepository) UpdateBalanceOptimistic(tx *sql.Tx, accountID int64, amount decimal.Decimal, currentVersion int64) error {
	query := `
		UPDATE accounts 
		SET balance = balance + $1, 
		    version = version + 1,
		    updated_at = NOW()
		WHERE account_id = $2 
		  AND version = $3
		  AND balance + $1 >= 0
	`

	result, err := tx.Exec(query, amount, accountID, currentVersion)
	if err != nil {
		return models.NewInternalError("failed to update balance", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.NewInternalError("failed to get rows affected", err)
	}

	if rowsAffected == 0 {
		// Check if it's a version mismatch or insufficient balance
		var currentBalance decimal.Decimal
		checkQuery := `SELECT balance FROM accounts WHERE account_id = $1`
		err := tx.QueryRow(checkQuery, accountID).Scan(&currentBalance)
		if err != nil {
			return models.NewInternalError("failed to check balance", err)
		}

		// If adding the amount would result in negative balance
		if currentBalance.Add(amount).IsNegative() {
			return models.NewInsufficientBalanceError()
		}

		// Otherwise, it's a version mismatch (concurrent modification)
		return models.NewConcurrentModificationError()
	}

	return nil
}
