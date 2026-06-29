package repository

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/lucashv/fin-api/internal/domain"
)

type InMemoryExpenseRepository struct {
	mu       sync.RWMutex
	expenses map[string]domain.Expense
}

func NewInMemoryExpenseRepository() *InMemoryExpenseRepository {
	return &InMemoryExpenseRepository{
		expenses: make(map[string]domain.Expense),
	}
}

func (r *InMemoryExpenseRepository) GetAll() ([]domain.Expense, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	expenses := make([]domain.Expense, 0, len(r.expenses))
	for _, e := range r.expenses {
		expenses = append(expenses, e)
	}

	return expenses, nil
}

func (r *InMemoryExpenseRepository) GetById(id string) (*domain.Expense, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	expense, ok := r.expenses[id]
	if !ok {
		return nil, domain.ErrNotFound
	}

	return &expense, nil
}

func (r *InMemoryExpenseRepository) Create(expense *domain.Expense) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	expense.ID = uuid.NewString()
	expense.CreatedAt = time.Now()
	expense.UpdatedAt = time.Now()

	r.expenses[expense.ID] = *expense

	return nil
}

func (r *InMemoryExpenseRepository) Update(expense *domain.Expense) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.expenses[expense.ID]; !ok {
		return domain.ErrNotFound
	}

	expense.UpdatedAt = time.Now()

	r.expenses[expense.ID] = *expense

	return nil
}

func (r *InMemoryExpenseRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.expenses[id]; !ok {
		return domain.ErrNotFound
	}

	delete(r.expenses, id)

	return nil
}
