package handler

import (
	"encoding/json"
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

		}
	}
}

func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {

}

func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {

}

func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {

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
