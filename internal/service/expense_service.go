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

func (s *ExpenseServiceImpl) CreateExpense(expense *domain.Expense) (*domain.Expense, error) {
	if strings.TrimSpace(expense.Name) == "" {
		return nil, domain.ErrInvalidInput
	}

	expense.Status = domain.StatusPending
	if err := s.repo.Create(expense); err != nil {
		return nil, err
	}

	return expense, nil
}

func (s *ExpenseServiceImpl) UpdateExpense(expense *domain.Expense) (*domain.Expense, error) {
	if strings.TrimSpace(expense.Name) == "" {
		return nil, domain.ErrInvalidInput
	}

	if err := s.repo.Update(expense); err != nil {
		return nil, err
	}

	return expense, nil
}

func (s *ExpenseServiceImpl) DeleteExpense(id string) error {
	if strings.TrimSpace(id) == "" {
		return domain.ErrInvalidInput
	}
	return s.repo.Delete(id)
}
