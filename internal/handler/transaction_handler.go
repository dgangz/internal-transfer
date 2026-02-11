package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"internal-ltransfer/internal/models"
	"internal-ltransfer/internal/service"
	"internal-ltransfer/internal/telemetry"

	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

// TransactionHandler handles HTTP requests for transaction operations
type TransactionHandler struct {
	transactionService *service.TransactionService
}

// NewTransactionHandler creates a new TransactionHandler
func NewTransactionHandler(transactionService *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

// CreateTransaction handles POST /transactions
func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	logger := log.Ctx(r.Context())
	var req models.CreateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error().Err(err).Msg("Failed to decode transaction request body")
		respondWithError(w, http.StatusBadRequest, models.ErrCodeInvalidRequest, "Invalid request body")
		return
	}

	// Parse amount for telemetry (before processing)
	amount, _ := decimal.NewFromString(req.Amount)
	amountFloat, _ := amount.Float64()

	err := h.transactionService.ProcessTransaction(r.Context(), req)
	if err != nil {
		// Check if it's our custom AppError
		var appErr *models.AppError
		if errors.As(err, &appErr) {
			// Log transaction failure with full context
			logger.Error().
				Err(err).
				Str("error_code", string(appErr.Code)).
				Int64("source_account_id", req.SourceAccountID).
				Int64("destination_account_id", req.DestinationAccountID).
				Str("amount", req.Amount).
				Msg("Transaction failed")
			
			// Automatically record telemetry for transaction failures
			if appErr.TelemetryLabel != "" {
				telemetry.RecordTransactionFailed(r.Context(), appErr.TelemetryLabel)
			}
			respondWithJSON(w, appErr.HTTPStatus, appErr.ToErrorResponse())
			return
		}
		// Fallback for unexpected errors
		logger.Error().Err(err).
			Int64("source_account_id", req.SourceAccountID).
			Int64("destination_account_id", req.DestinationAccountID).
			Msg("Unexpected error processing transaction")
		telemetry.RecordTransactionFailed(r.Context(), "unknown_error")
		respondWithError(w, http.StatusInternalServerError, models.ErrCodeInternalError, "Internal server error")
		return
	}

	// Log successful transaction
	logger.Info().
		Int64("source_account_id", req.SourceAccountID).
		Int64("destination_account_id", req.DestinationAccountID).
		Str("amount", req.Amount).
		Msg("Transaction processed successfully")

	// Record successful transaction
	telemetry.RecordTransactionProcessed(r.Context(), amountFloat)
	w.WriteHeader(http.StatusCreated)
}
