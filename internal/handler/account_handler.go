package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"internal-ltransfer/internal/models"
	"internal-ltransfer/internal/service"
	"internal-ltransfer/internal/telemetry"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

// AccountHandler handles HTTP requests for account operations
type AccountHandler struct {
	accountService *service.AccountService
}

// NewAccountHandler creates a new AccountHandler
func NewAccountHandler(accountService *service.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

// CreateAccount handles POST /accounts
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	logger := log.Ctx(r.Context())
	var req models.CreateAccountRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.Error().Err(err).Msg("Failed to decode request body")
		respondWithError(w, http.StatusBadRequest, models.ErrCodeInvalidRequest, "Invalid request body")
		return
	}

	err := h.accountService.CreateAccount(r.Context(), req)
	if err != nil {
		// Check if it's our custom AppError
		var appErr *models.AppError
		if errors.As(err, &appErr) {
			// Log the error with context
			logger.Error().
				Err(err).
				Str("error_code", string(appErr.Code)).
				Int64("account_id", req.AccountID).
				Msg("Failed to create account")
			
			// Automatically record telemetry for account creation errors
			if appErr.TelemetryLabel != "" {
				telemetry.RecordAccountCreationFailed(r.Context(), appErr.TelemetryLabel)
			}
			respondWithJSON(w, appErr.HTTPStatus, appErr.ToErrorResponse())
			return
		}
		// Fallback for unexpected errors
		logger.Error().Err(err).Msg("Unexpected error creating account")
		respondWithError(w, http.StatusInternalServerError, models.ErrCodeInternalError, "Internal server error")
		return
	}

	// Record successful account creation
	logger.Info().Int64("account_id", req.AccountID).Msg("Account created successfully")
	telemetry.RecordAccountCreated(r.Context())
	w.WriteHeader(http.StatusCreated)
}

// GetAccount handles GET /accounts/{account_id}
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	logger := log.Ctx(r.Context())
	vars := mux.Vars(r)
	accountIDStr := vars["account_id"]

	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		logger.Error().Err(err).Str("account_id_str", accountIDStr).Msg("Invalid account ID format")
		respondWithError(w, http.StatusBadRequest, models.ErrCodeInvalidAccountID, "Invalid account ID")
		return
	}

	account, err := h.accountService.GetAccount(r.Context(), accountID)
	if err != nil {
		// Check if it's our custom AppError
		var appErr *models.AppError
		if errors.As(err, &appErr) {
			logger.Error().
				Err(err).
				Str("error_code", string(appErr.Code)).
				Int64("account_id", accountID).
				Msg("Failed to get account")
			respondWithJSON(w, appErr.HTTPStatus, appErr.ToErrorResponse())
			return
		}
		// Fallback for unexpected errors
		logger.Error().Err(err).Int64("account_id", accountID).Msg("Unexpected error getting account")
		respondWithError(w, http.StatusInternalServerError, models.ErrCodeInternalError, "Internal server error")
		return
	}

	logger.Info().Int64("account_id", accountID).Msg("Account retrieved successfully")
	respondWithJSON(w, http.StatusOK, account)
}

// Helper functions

func respondWithError(w http.ResponseWriter, code int, errCode models.ErrorCode, message string) {
	respondWithJSON(w, code, models.NewErrorResponse(errCode, message))
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal server error","code":"INTERNAL_ERROR"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
