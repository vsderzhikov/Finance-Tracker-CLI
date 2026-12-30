package tracker

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"
)

var date29December = time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC)
var date30December = time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)

var categoryFood = "еда"

func TestJournal_Add(t *testing.T) {
	t.Run("Добавление корректной транзакции", func(t *testing.T) {
		journal := NewJournal()

		wantTransaction, err := NewTransaction(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления эталонной транзакции: %v", err)
		}
		wantTransaction.id = 1

		id, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		if id != 1 {
			t.Errorf("Ошибка: id транзакции (%d) не совпадает с ожидаемым id (%d)", id, 1)
		}

		if journal.nextID != 2 {
			t.Errorf("Ошибка: следующий id транзакции (%d) не совпадает с ожидаемым следующим id (%d)", journal.nextID, 2)
		}

		if len(journal.transactions) != 1 {
			t.Errorf("Ошибка: кол-во записей в журнале (%d) не совпадает с ожидаемым кол-вом (%d)", len(journal.transactions), 1)
		}

		transaction, ok := journal.transactions[id]

		if !ok {
			t.Fatalf("Ошибка: запись в журнале не найдена")
		}

		if transaction != *wantTransaction {
			t.Errorf("Ошибка: новая транзакция (%+v) не соответствует ожидаемой (%+v)", transaction, *wantTransaction)
		}
	})

	t.Run("Добавление невалидной транзакции", func(t *testing.T) {
		journal := NewJournal()

		testDTO := transactionDTO
		testDTO.AmountKopecks = -100

		id, err := journal.Add(testDTO)

		wantErr := ErrInvalidAmount

		if !errors.Is(err, wantErr) {
			t.Errorf("Ошибка: полученная ошибка валидации (%v) не соответствует ожидаемой (%v)", err, wantErr)
		}

		if id != 0 {
			t.Errorf("Ошибка: было получено id, отличное от 0")
		}

		if journal.nextID != 1 {
			t.Errorf("Ошибка: значение nextID изменилось")
		}

		if len(journal.transactions) != 0 {
			t.Errorf("Ошибка: количество записей в журнале не равно 0")
		}
	})

	t.Run("Последовательное добавление нескольких транзакций", func(t *testing.T) {
		journal := NewJournal()
		testDTO := transactionDTO

		amounts := []int64{100, 200, 300}

		for i, amount := range amounts {
			testDTO.AmountKopecks = amount

			wantID := uint64(i + 1)

			id, err := journal.Add(testDTO)

			if err != nil {
				t.Fatalf("Ошибка сохранения транзакции: %v, итерация: %d", err, i+1)
			}

			if id != wantID {
				t.Errorf("Ошибка: id транзакции (%d) отличается от ожидаемого (%d)", id, wantID)
			}
		}

		if len(journal.transactions) != len(amounts) {
			t.Errorf("Ошибка: количество записей в журнале (%d) не совпадает с ожидаемым (%d)", len(journal.transactions), len(amounts))
		}

		if journal.nextID != uint64(len(amounts)+1) {
			t.Errorf("Ошибка: значение следующего id (%d) не совпадает с ожидаемым (%d)", journal.nextID, len(amounts)+1)
		}

		for i, amount := range amounts {
			wantID := uint64(i + 1)
			transaction, ok := journal.transactions[wantID]

			if !ok {
				t.Errorf("Ошибка: не найдено транзакции с id %d", wantID)

				continue
			}

			if transaction.amountKopecks != amount {
				t.Errorf("Ошибка: значение суммы транзакции (%d) не совпадает с ожидаемым (%d)", transaction.amountKopecks, amount)
			}
		}

	})

	t.Run("Добавление после удаления", func(t *testing.T) {
		journal := NewJournal()

		firstID, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка сохранения первой транзакции: %v", err)
		}

		secondID, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка сохранения второй транзакции: %v", err)
		}

		if err = journal.Delete(secondID); err != nil {
			t.Fatalf("Ошибка удаления транзакции: %v", err)
		}

		thirdID, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка сохранения третьей транзакции: %v", err)
		}

		if thirdID != 3 {
			t.Errorf("Ошибка: id новой транзакции (%d) не совпадает с ожидаемым id (%d)", thirdID, 3)
		}

		if journal.nextID != 4 {
			t.Errorf("Ошибка: значение следующего id (%d) не совпадает с ожидаемым (%d)", journal.nextID, 4)
		}

		if len(journal.transactions) != 2 {
			t.Errorf("Ошибка: количество транзакций в журнале (%d) не совпадает с ожидаемым (%d)", len(journal.transactions), 2)
		}

		if _, ok := journal.transactions[firstID]; !ok {
			t.Errorf("первая транзакция отсутствует")
		}

		if _, ok := journal.transactions[secondID]; ok {
			t.Errorf("Ошибка: вторая транзакция присутствует")
		}

		if _, ok := journal.transactions[thirdID]; !ok {
			t.Errorf("Ошибка: третья транзакция отсутствует")
		}
	})
}

func TestJournal_Get(t *testing.T) {
	journal := NewJournal()

	id, err := journal.Add(transactionDTO)

	if err != nil {
		t.Fatalf("Ошибка добавления транзакции: %v", err)
	}

	t.Run("Существующая транзакция", func(t *testing.T) {
		transaction, err := journal.Get(id)

		if err != nil {
			t.Fatalf("Ошибка поиска транзакции: %v", err)
		}

		if transaction.id != id {
			t.Errorf("Полученный id (%d) отличается от ожидаемого (%d)", transaction.id, id)
		}
	})

	t.Run("Несуществующая транзакция", func(t *testing.T) {
		if _, err := journal.Get(9); !errors.Is(err, ErrTransactionNotFound) {
			t.Errorf("Ошибка поиска транзакции: %v", err)
		}
	})
}

func TestJournal_Delete(t *testing.T) {
	t.Run("Удаление существующей транзакции", func(t *testing.T) {
		journal := NewJournal()

		id, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		nextID := journal.nextID

		err = journal.Delete(id)

		if err != nil {
			t.Fatalf("Ошибка удаления транзакции: %v", err)
		}

		if len(journal.transactions) != 0 {
			t.Errorf("Ошибка удаления: записи в журнале остались")
		}

		if nextID != journal.nextID {
			t.Errorf("Ошибка удаления: счетчик id изменился")
		}
	})

	t.Run("Повторное удаление уже удалённой транзакции", func(t *testing.T) {
		journal := NewJournal()

		id, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		err = journal.Delete(id)

		if err != nil {
			t.Fatalf("Ошибка удаления первой транзакции: %v", err)
		}

		err = journal.Delete(id)

		if !errors.Is(err, ErrTransactionNotFound) {
			t.Fatalf("Ошибка повторного удаления транзакции: %v", err)
		}
	})
}

func TestJournal_Update(t *testing.T) {
	t.Run("Успешное частичное обновление", func(t *testing.T) {
		journal := NewJournal()

		id, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		beforeUpdateTransaction, err := journal.Get(id)

		if err != nil {
			t.Fatalf("Ошибка поиска транзакции: %v", err)
		}

		amountKopecks := int64(120)
		note := ""

		dto := UpdateTransactionDTO{
			AmountKopecks: &amountKopecks,
			Note:          &note,
		}

		wantTransaction := beforeUpdateTransaction
		wantTransaction.amountKopecks = amountKopecks
		wantTransaction.note = note

		err = journal.Update(id, dto)

		if err != nil {
			t.Fatalf("Ошибка обновления транзакции: %v", err)
		}

		afterUpdateTransaction, err := journal.Get(id)

		if err != nil {
			t.Fatalf("Ошибка поиска транзакции: %v", err)
		}

		if afterUpdateTransaction != wantTransaction {
			t.Fatalf("Ошибка: обновленная транзакция (%+v) не соответствует ожидаемой (%+v)", afterUpdateTransaction, wantTransaction)
		}
	})

	t.Run("Невалидное обновление", func(t *testing.T) {
		journal := NewJournal()

		id, err := journal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		beforeUpdateTransaction, err := journal.Get(id)
		if err != nil {
			t.Fatalf("Ошибка поиска транзакции: %v", err)
		}

		amountKopecks := int64(-100)

		dto := UpdateTransactionDTO{
			AmountKopecks: &amountKopecks,
		}

		err = journal.Update(id, dto)

		if !errors.Is(err, ErrInvalidAmount) {
			t.Fatalf("Ошибка! Ошибка валидации (%v) не соответствует ожидаемой (%v)", err, ErrInvalidAmount)
		}

		afterUpdateTransaction, err := journal.Get(id)

		if err != nil {
			t.Fatalf("Ошибка поиска транзакции: %v", err)
		}

		if beforeUpdateTransaction != afterUpdateTransaction {
			t.Fatalf("Ошибка! Транзакция не должна была обновиться")
		}

	})
}

func TestJournal_List(t *testing.T) {

	journal, firstID, secondID, thirdID := setupTestJournal(t)

	t.Run("Получение всех транзакций", func(t *testing.T) {
		transactions, err := journal.List(TransactionFilter{})

		if err != nil {
			t.Fatalf("Ошибка получения транзакций: %v", err)
		}

		if len(transactions) != 3 {
			t.Fatalf("Ошибка: количество транзакций (%d) не соответствует ожидаемому (%d)", len(transactions), 3)
		}

		if transactions[0].id != secondID || transactions[1].id != firstID || transactions[2].id != thirdID {
			t.Errorf("Ошибка сортировки: ожидаемый порядок транзакций не получен")
		}
	})

	t.Run("Получение отфильтрованных транзакций", func(t *testing.T) {
		transactions, err := journal.List(TransactionFilter{From: &date30December, To: &date30December, Category: &categoryFood})

		if err != nil {
			t.Fatalf("Ошибка получения транзакций: %v", err)
		}

		if len(transactions) != 1 {
			t.Fatalf("Ошибка: количество транзакций (%d) не соответствует ожидаемому (%d)", len(transactions), 1)
		}

		if transactions[0].id != firstID {
			t.Errorf("Ошибка: получена неправильная транзакция")
		}
	})

	t.Run("Передача некорректного фильтра", func(t *testing.T) {
		transactions, err := journal.List(TransactionFilter{From: &date30December, To: &date29December})

		if !errors.Is(err, ErrInvalidDateRange) {
			t.Errorf("Ошибка (%v) отличается от ожидаемой (%v)", err, ErrInvalidDateRange)
		}

		if transactions != nil {
			t.Errorf("Ошибка: ожидался nil-срез")
		}
	})
}

func TestJournal_Categories(t *testing.T) {
	journal, _, _, _ := setupTestJournal(t)

	wantCategories := []string{"еда", "зарплата"}

	categories := journal.Categories()

	if !slices.Equal(categories, wantCategories) {
		t.Fatalf("Ошибка: полученные категории (%v) отличаются от ожидаемых (%v)", categories, wantCategories)
	}
}

func TestJournal_Summary(t *testing.T) {
	t.Run("Получение отчёта", func(t *testing.T) {
		journal, _, _, _ := setupTestJournal(t)

		fourthTransaction := transactionDTO
		fourthTransaction.TransactionType = TransactionTypeExpense
		fourthTransaction.Category = "транспорт"
		fourthTransaction.AmountKopecks = 30000

		_, err := journal.Add(fourthTransaction)
		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		wantSummary := Summary{
			IncomeKopecks:  12000,
			ExpenseKopecks: 54000,
			BalanceKopecks: -42000,
			CategoryExpenses: []CategoryExpense{
				{Name: "транспорт", AmountKopecks: 30000},
				{Name: "еда", AmountKopecks: 24000},
			},
		}

		summary, err := journal.Summary(TransactionFilter{})

		if err != nil {
			t.Fatalf("Ошибка получения отчета: %v", err)
		}

		if summary.IncomeKopecks != wantSummary.IncomeKopecks ||
			summary.ExpenseKopecks != wantSummary.ExpenseKopecks ||
			summary.BalanceKopecks != wantSummary.BalanceKopecks ||
			!slices.Equal(summary.CategoryExpenses, wantSummary.CategoryExpenses) {
			t.Fatalf("Ошибка: полученный отчет (%+v) не совпадает с ожидаемым (%+v)", summary, wantSummary)
		}
	})

	t.Run("Переполнение суммы", func(t *testing.T) {
		journal := NewJournal()

		firstTransaction := transactionDTO
		firstTransaction.AmountKopecks = math.MaxInt64 - 100
		_, err := journal.Add(firstTransaction)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		secondTransaction := transactionDTO
		secondTransaction.AmountKopecks = 101
		_, err = journal.Add(secondTransaction)

		if err != nil {
			t.Fatalf("Ошибка добавления транзакции: %v", err)
		}

		summary, err := journal.Summary(TransactionFilter{})

		if !errors.Is(err, ErrAmountOverflow) {
			t.Errorf("Ошибка (%v) отличается от ожидаемой (%v)", err, ErrAmountOverflow)
		}

		if summary != nil {
			t.Errorf("Ошибка: ожидался пустой отчет")
		}
	})
}

func setupTestJournal(t *testing.T) (*Journal, uint64, uint64, uint64) {
	t.Helper()

	journal := NewJournal()

	firstTransaction := transactionDTO
	firstTransaction.Date = date30December
	firstTransaction.Category = categoryFood
	firstTransaction.TransactionType = TransactionTypeExpense

	firstID, err := journal.Add(firstTransaction)
	if err != nil {
		t.Fatalf("Ошибка добавления транзакции: %v", err)
	}

	secondTransaction := transactionDTO
	secondTransaction.Date = date30December
	secondTransaction.Category = "зарплата"
	secondTransaction.TransactionType = TransactionTypeIncome

	secondID, err := journal.Add(secondTransaction)
	if err != nil {
		t.Fatalf("Ошибка добавления транзакции: %v", err)
	}

	thirdTransaction := transactionDTO
	thirdTransaction.Date = date29December
	thirdTransaction.Category = categoryFood
	thirdTransaction.TransactionType = TransactionTypeExpense

	thirdID, err := journal.Add(thirdTransaction)
	if err != nil {
		t.Fatalf("Ошибка добавления транзакции: %v", err)
	}

	return journal, firstID, secondID, thirdID
}
