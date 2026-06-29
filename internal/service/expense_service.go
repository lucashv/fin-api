package service

import (
	"strings"

	"github.com/lucashv/fin-api/internal/domain"
)

type ExpenseServiceImpl struct {
	repo domain.ExpenseRepository
}

func NewExpenseServiceImpl(repo domain.ExpenseRepository) *ExpenseServiceImpl {
	return &ExpenseServiceImpl{
		repo: repo,
	}
}

func (s *ExpenseServiceImpl) GetAllExpenses() ([]domain.Expense, error) {
	return s.repo.GetAll()
}

func (s *ExpenseServiceImpl) GetExpenseById(id string) (*domain.Expense, error) {
	if strings.TrimSpace(id) == "" {
		return nil, domain.ErrInvalidInput
	}
	return s.repo.GetById(id)
}

func (s *ExpenseServiceImpl) CreateExpense(expense *domain.Expense) error {
	if strings.TrimSpace(expense.Name) == "" {
		return domain.ErrInvalidInput
	}

	expense.Status = domain.StatusPending

	return s.repo.Create(expense)
}

func (s *ExpenseServiceImpl) UpdateExpense(expense *domain.Expense) error {
	if strings.TrimSpace(expense.Name) == "" {
		return domain.ErrInvalidInput
	}

	return s.repo.Update(expense)
}

func (s *ExpenseServiceImpl) DeleteExpense(id string) error {
	if strings.TrimSpace(id) == "" {
		return domain.ErrInvalidInput
	}
	return s.repo.Delete(id)
}
