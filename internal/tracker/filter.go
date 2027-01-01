package tracker

import (
	"errors"
	"time"
)

var ErrInvalidDateRange = errors.New("некорректный период")

type TransactionFilter struct {
	From     *time.Time
	To       *time.Time
	Category *string
	Type     *TransactionType
}

func (f TransactionFilter) Validate() error {
	if f.Type != nil {
		if err := f.Type.Validate(); err != nil {
			return err
		}
	}

	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return ErrInvalidDateRange
	}

	return nil
}

func (f TransactionFilter) Matches(transaction Transaction) bool {
	if f.From != nil && transaction.Date.Before(*f.From) {
		return false
	}

	if f.To != nil && transaction.Date.After(*f.To) {
		return false
	}

	if f.Category != nil && transaction.Category != *f.Category {
		return false
	}

	if f.Type != nil && transaction.TransactionType != *f.Type {
		return false
	}

	return true
}
