package service

import (
	"context"
	"database/sql"

	"internal-ltransfer/internal/models"
	"internal-ltransfer/internal/repository"

	"github.com/shopspring/decimal"
)

// TransactionService handles business logic for transactions
type TransactionService struct {
	db              *sql.DB
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
}

// NewTransactionService creates a new TransactionService
func NewTransactionService(db *sql.DB, accountRepo *repository.AccountRepository, transactionRepo *repository.TransactionRepository) *TransactionService {
	return &TransactionService{
		db:              db,
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

// ProcessTransaction processes a transfer between two accounts atomically
func (s *TransactionService) ProcessTransaction(ctx context.Context, req models.CreateTransactionRequest) error {
	// Validate input
	if req.SourceAccountID <= 0 {
		return models.NewInvalidAccountIDError("source_account_id must be a positive number")
	}

	if req.DestinationAccountID <= 0 {
		return models.NewInvalidAccountIDError("destination_account_id must be a positive number")
	}

	if req.SourceAccountID == req.DestinationAccountID {
		return models.NewSameAccountError()
	}

	// Parse and validate amount
	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return models.NewInvalidAmountError("invalid amount format")
	}

	if amount.LessThanOrEqual(decimal.Zero) {
		return models.NewInvalidAmountError("amount must be greater than zero")
	}

	// Start database transaction
	tx, err := s.db.Begin()
	if err != nil {
		return models.NewInternalError("failed to start transaction", err)
	}
	defer tx.Rollback()

	// Optimistic locking approach: Read current versions first
	sourceAccount, err := s.accountRepo.GetAccountForUpdate(tx, req.SourceAccountID)
	if err != nil {
		return err // Already wrapped in AppError from repository
	}

	destinationAccount, err := s.accountRepo.GetAccountForUpdate(tx, req.DestinationAccountID)
	if err != nil {
		return err // Already wrapped in AppError from repository
	}

	// Deduct from source account with optimistic locking
	err = s.accountRepo.UpdateBalanceOptimistic(tx, req.SourceAccountID, amount.Neg(), sourceAccount.Version)
	if err != nil {
		return err // Already wrapped in AppError from repository
	}

	// Add to destination account with optimistic locking
	err = s.accountRepo.UpdateBalanceOptimistic(tx, req.DestinationAccountID, amount, destinationAccount.Version)
	if err != nil {
		return err // Already wrapped in AppError from repository
	}

	// Record transaction
	err = s.transactionRepo.CreateTransaction(tx, req.SourceAccountID, req.DestinationAccountID, amount)
	if err != nil {
		return models.NewTransactionFailedError("failed to record transaction", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return models.NewInternalError("failed to commit transaction", err)
	}

	// Success - no telemetry needed here, handler will record it
	return nil
}
