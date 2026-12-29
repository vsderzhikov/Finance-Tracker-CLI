package tracker

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidAmount = errors.New("сумма должна быть положительной")
var ErrIncorrectType = errors.New("тип операции некорректный")
var ErrEmptyDate = errors.New("дата не должна быть пустой")
var ErrMaxLengthNote = errors.New("длина комментария превышает 300 символов")

var ErrEmptyCategory = errors.New("категория не должна быть пустой")
var ErrMaxLengthCategory = errors.New("длина категории превышает 40 символов")

type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

const (
	categoryMinLength int = 1
	categoryMaxLength int = 40
	noteMaxLength     int = 300
)

type Transaction struct {
	id              uint64
	transactionType TransactionType
	amountKopecks   int64
	category        string
	date            time.Time
	note            string
}

func NewTransaction(transactionType TransactionType, amountKopecks int64, category string, date time.Time, note string) (*Transaction, error) {
	category = strings.TrimSpace(category)
	category = strings.ToLower(category)

	t := Transaction{
		transactionType: transactionType,
		amountKopecks:   amountKopecks,
		category:        category,
		date:            date,
		note:            note,
	}

	if err := t.Validate(); err != nil {
		return nil, err
	}

	return &t, nil
}

func (t Transaction) Validate() error {
	if t.amountKopecks <= 0 {
		return ErrInvalidAmount
	}

	categoryLen := utf8.RuneCountInString(t.category)

	if categoryLen < categoryMinLength {
		return ErrEmptyCategory
	}

	if categoryLen > categoryMaxLength {
		return ErrMaxLengthCategory
	}

	if utf8.RuneCountInString(t.note) > noteMaxLength {
		return ErrMaxLengthNote
	}

	if t.date.IsZero() {
		return ErrEmptyDate
	}

	switch t.transactionType {
	case TransactionTypeExpense, TransactionTypeIncome:
	default:
		return ErrIncorrectType
	}

	return nil
}
