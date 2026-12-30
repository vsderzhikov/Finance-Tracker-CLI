package tracker

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var testDate = time.Date(2026, 12, 29, 15, 40, 0, 0, time.UTC)

var transactionDTO = CreateTransactionDTO{
	TransactionType: TransactionTypeExpense,
	AmountKopecks:   12000,
	Category:        "category",
	Date:            testDate,
	Note:            "note",
}

func TestNewTransaction_Amount(t *testing.T) {
	tests := []struct {
		name          string
		amountKopecks int64
		wantErr       error
	}{
		{name: "Положительная сумма", amountKopecks: 1000, wantErr: nil},
		{name: "Отрицательная сумма", amountKopecks: -100, wantErr: ErrInvalidAmount},
		{name: "Нулевая сумма", amountKopecks: 0, wantErr: ErrInvalidAmount},
		{name: "Минимально допустимая сумма", amountKopecks: 1, wantErr: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			dto := transactionDTO
			dto.AmountKopecks = test.amountKopecks

			transaction, err := NewTransaction(dto)

			checkTransactionResult(t, transaction, test.wantErr, err)

			if test.wantErr != nil {
				return
			}

			if transaction.amountKopecks != test.amountKopecks {
				t.Errorf("Ошибка! Сумма переданной транзакции (%d) отличается от суммы тестовой транзакции (%d)", transaction.amountKopecks, test.amountKopecks)
			}
		})
	}
}

func TestNewTransaction_Type(t *testing.T) {
	tests := []struct {
		name            string
		transactionType TransactionType
		wantErr         error
	}{
		{name: "Тип доходы", transactionType: TransactionTypeIncome, wantErr: nil},
		{name: "Тип расходы", transactionType: TransactionTypeExpense, wantErr: nil},
		{name: "Неверный тип", transactionType: "incorrect_type", wantErr: ErrIncorrectType},
		{name: "Пустой тип", transactionType: "", wantErr: ErrIncorrectType},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dto := transactionDTO
			dto.TransactionType = test.transactionType

			transaction, err := NewTransaction(dto)

			checkTransactionResult(t, transaction, test.wantErr, err)

			if test.wantErr != nil {
				return
			}

			if transaction.transactionType != test.transactionType {
				t.Errorf("Ошибка! Тип транзакции (%s) отличается от типа тестовой транзакции (%s)", transaction.transactionType, test.transactionType)
			}
		})
	}
}

func TestNewTransaction_Category(t *testing.T) {
	tests := []struct {
		name         string
		category     string
		wantCategory string
		wantErr      error
	}{
		{name: "Обычная категория", category: "еда", wantCategory: "еда", wantErr: nil},
		{name: "Пустая категория", category: "", wantErr: ErrEmptyCategory},
		{name: "Только пробелы", category: " ", wantErr: ErrEmptyCategory},
		{name: "Минимальная длина", category: "a", wantCategory: "a", wantErr: nil},
		{name: "Максимальная длина", category: strings.Repeat("я", 40), wantCategory: strings.Repeat("я", 40), wantErr: nil},
		{name: "Максимальная длина с пробелами", category: " " + strings.Repeat("я", 40) + " ", wantCategory: strings.Repeat("я", 40), wantErr: nil},
		{name: "Превышение длины", category: strings.Repeat("я", 41), wantErr: ErrMaxLengthCategory},
		{name: "Лишние пробелы", category: " еда ", wantCategory: "еда", wantErr: nil},
		{name: "Верхний регистр", category: "ЕДА", wantCategory: "еда", wantErr: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dto := transactionDTO
			dto.Category = test.category

			transaction, err := NewTransaction(dto)

			checkTransactionResult(t, transaction, test.wantErr, err)

			if test.wantErr != nil {
				return
			}

			if transaction.category != test.wantCategory {
				t.Errorf("Ошибка! Категория транзакции (%q) отличается от категории тестовой транзакции (%q)", transaction.category, test.wantCategory)
			}
		})
	}
}

func TestNewTransaction_Note(t *testing.T) {
	tests := []struct {
		name    string
		note    string
		wantErr error
	}{
		{name: "Максимальная длина", note: strings.Repeat("я", 300), wantErr: nil},
		{name: "Превышение длины", note: strings.Repeat("я", 301), wantErr: ErrMaxLengthNote},
		{name: "Пустой комментарий", note: "", wantErr: nil},
		{name: "Комментарий с пробелами и смешанным регистром", note: " Покупка Молока ", wantErr: nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dto := transactionDTO
			dto.Note = test.note

			transaction, err := NewTransaction(dto)

			checkTransactionResult(t, transaction, test.wantErr, err)

			if test.wantErr != nil {
				return
			}

			if transaction.note != test.note {
				t.Errorf("Ошибка! Комментарий транзакции (%q) отличается от комментария переданной транзакции (%q)", transaction.note, test.note)
			}
		})
	}
}

func TestNewTransaction_Date(t *testing.T) {
	tests := []struct {
		name    string
		date    time.Time
		wantErr error
	}{
		{name: "Корректная дата", date: testDate, wantErr: nil},
		{name: "Пустая дата", date: time.Time{}, wantErr: ErrEmptyDate},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dto := transactionDTO
			dto.Date = test.date

			transaction, err := NewTransaction(dto)

			checkTransactionResult(t, transaction, test.wantErr, err)

			if test.wantErr != nil {
				return
			}

			if !transaction.date.Equal(test.date) {
				t.Errorf("Ошибка! Дата транзакции (%s) отличается от даты переданной транзакции (%s)", transaction.date, test.date)
			}
		})
	}
}

func checkTransactionResult(t *testing.T, transaction *Transaction, wantErr, err error) {
	t.Helper()

	if !errors.Is(err, wantErr) {
		t.Fatalf("Ошибка! Ожидаемый результат: %v, фактический результат: %v", wantErr, err)
	}

	if wantErr != nil && transaction != nil {
		t.Fatalf("Ошибка! Транзакция не должна быть создана")
	}

	if wantErr == nil && transaction == nil {
		t.Fatalf("Ошибка! Транзакция не создана")
	}
}
