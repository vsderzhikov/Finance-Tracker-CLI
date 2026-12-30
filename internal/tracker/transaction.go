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

var ErrUpdateDTOIsEmpty = errors.New("нет данных на обновление")

type TransactionType string

func (t TransactionType) Validate() error {
	switch t {
	case TransactionTypeExpense, TransactionTypeIncome:
		return nil
	default:
		return ErrIncorrectType
	}
}

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

const (
	categoryMinLength int = 1
	categoryMaxLength int = 40
	noteMaxLength     int = 300
)

type CreateTransactionDTO struct {
	TransactionType TransactionType
	AmountKopecks   int64
	Category        string
	Date            time.Time
	Note            string
}

type UpdateTransactionDTO struct {
	TransactionType *TransactionType
	AmountKopecks   *int64
	Category        *string
	Date            *time.Time
	Note            *string
}

func (dto UpdateTransactionDTO) isEmpty() bool {
	return dto == UpdateTransactionDTO{}
}

type Transaction struct {
	id              uint64
	transactionType TransactionType
	amountKopecks   int64
	category        string
	date            time.Time
	note            string
}

func NewTransaction(dto CreateTransactionDTO) (*Transaction, error) {

	t := Transaction{
		transactionType: dto.TransactionType,
		amountKopecks:   dto.AmountKopecks,
		category:        normalizeCategory(dto.Category),
		date:            normalizeDate(dto.Date),
		note:            dto.Note,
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

	if err := t.transactionType.Validate(); err != nil {
		return err
	}

	return nil
}

func (t *Transaction) update(dto UpdateTransactionDTO) error {
	if dto.isEmpty() {
		return ErrUpdateDTOIsEmpty
	}

	if dto.TransactionType != nil {
		t.transactionType = *dto.TransactionType
	}

	if dto.AmountKopecks != nil {
		t.amountKopecks = *dto.AmountKopecks
	}

	if dto.Category != nil {
		t.category = normalizeCategory(*dto.Category)
	}

	if dto.Date != nil {
		t.date = normalizeDate(*dto.Date)
	}

	if dto.Note != nil {
		t.note = *dto.Note
	}

	return t.Validate()
}

func normalizeCategory(category string) string {
	category = strings.TrimSpace(category)
	category = strings.ToLower(category)

	return category
}

func normalizeDate(date time.Time) time.Time {
	year, month, day := date.Date()

	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
