package service

import (
	"context"

	"internal-ltransfer/internal/models"
	"internal-ltransfer/internal/repository"

	"github.com/shopspring/decimal"
)

// AccountService handles business logic for accounts
type AccountService struct {
	accountRepo *repository.AccountRepository
}

// NewAccountService creates a new AccountService
func NewAccountService(accountRepo *repository.AccountRepository) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
	}
}

// CreateAccount creates a new account with validation
func (s *AccountService) CreateAccount(ctx context.Context, req models.CreateAccountRequest) error {
	// Validate account ID
	if req.AccountID <= 0 {
		return models.NewInvalidAccountIDError("account_id must be a positive number")
	}

	// Parse and validate initial balance
	balance, err := decimal.NewFromString(req.InitialBalance)
	if err != nil {
		return models.NewInvalidBalanceError("invalid initial_balance format")
	}

	if balance.IsNegative() {
		return models.NewInvalidBalanceError("initial_balance cannot be negative")
	}

	// Create account
	return s.accountRepo.CreateAccount(req.AccountID, balance)
}

// GetAccount retrieves an account by ID
func (s *AccountService) GetAccount(ctx context.Context, accountID int64) (*models.Account, error) {
	if accountID <= 0 {
		return nil, models.NewInvalidAccountIDError("account_id must be a positive number")
	}

	return s.accountRepo.GetAccount(accountID)
}
