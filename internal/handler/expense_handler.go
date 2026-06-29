package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/lucashv/fin-api/internal/domain"
)

type ExpenseHandler struct {
	service domain.ExpenseService
}

func NewExpenseHandler(service domain.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{
		service: service,
	}
}

type ExpenseRequest struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Recurring   bool      `json:"recurring"`
	DueDate     time.Time `json:"dueDate"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func (h *ExpenseHandler) GetAllExpenses(w http.ResponseWriter, r *http.Request) {
	expenses, err := h.service.GetAllExpenses()
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err)
		return
	}

	h.respond(w, http.StatusOK, expenses)
}

func (h *ExpenseHandler) GetExpenseById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	expense, err := h.service.GetExpenseById(id)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			h.respondError(w, http.StatusNotFound, err)
		default:
			h.respondError(w, http.StatusInternalServerError, err)
		}
	}

	h.respond(w, http.StatusOK, expense)
}

func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req ExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}

	expense := &domain.Expense{
		Name:        req.Name,
		Description: req.Description,
		Status:      domain.Status(req.Status),
		Recurring:   req.Recurring,
		DueDate:     req.DueDate,
	}

	expense, err := h.service.CreateExpense(expense)
	if err != nil {
		var httpStatus int
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			httpStatus = http.StatusBadRequest
		default:
			httpStatus = http.StatusInternalServerError
		}
		h.respondError(w, httpStatus, err)
		return
	}

	h.respond(w, http.StatusCreated, expense)
}

func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	var req ExpenseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, errors.New("invalid request body"))
		return
	}

	expense := &domain.Expense{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Status:      domain.Status(req.Status),
		Recurring:   req.Recurring,
		DueDate:     req.DueDate,
	}

	expense, err := h.service.UpdateExpense(expense)
	if err != nil {
		var httpStatus int
		switch {
		case errors.Is(err, domain.ErrNotFound):
			httpStatus = http.StatusNotFound
		case errors.Is(err, domain.ErrInvalidInput):
			httpStatus = http.StatusBadRequest
		default:
			httpStatus = http.StatusInternalServerError
		}
		h.respondError(w, httpStatus, err)
		return
	}

	h.respond(w, http.StatusOK, expense)
}

func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.service.DeleteExpense(id); err != nil {
		var httpStatus int
		switch {
		case errors.Is(err, domain.ErrInvalidInput):
			httpStatus = http.StatusBadRequest
		case errors.Is(err, domain.ErrNotFound):
			httpStatus = http.StatusNotFound
		default:
			httpStatus = http.StatusInternalServerError
		}
		h.respondError(w, httpStatus, err)
	}

	h.respond(w, http.StatusNoContent, nil)
}

func (h *ExpenseHandler) respond(w http.ResponseWriter, httpStatus int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func (h *ExpenseHandler) respondError(w http.ResponseWriter, httpStatus int, err error) {
	h.respond(w, httpStatus, ErrorResponse{Error: err.Error()})
}
