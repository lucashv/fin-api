package domain

import (
	"errors"
	"time"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusPaid    Status = "paid"
	StatusOverdue Status = "overdue"
)

type Expense struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"dueDate"`
	Recurring   bool      `json:"recurring"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type ExpenseRepository interface {
	GetAll() ([]Expense, error)
	GetById(id string) (*Expense, error)
	Create(expense *Expense) error
	Update(expense *Expense) error
	Delete(id string) error
}

type ExpenseService interface {
	GetAllExpenses() ([]Expense, error)
	GetExpenseById(id string) (*Expense, error)
	CreateExpense(expense *Expense) (*Expense, error)
	UpdateExpense(expense *Expense) (*Expense, error)
	DeleteExpense(id string) error
}

var (
	ErrNotFound     = errors.New("expense not found")
	ErrInvalidInput = errors.New("invalid input")
)
