package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/vsderzhikov/Finance-Tracker-CLI/internal/tracker"
)

func TestJSONStorage_Load(t *testing.T) {
	t.Run("Загрузка отсутствующего файла", func(t *testing.T) {
		storage, _ := setupTestStorage(t)

		journal, err := storage.Load()

		if err != nil {
			t.Fatalf("Ошибка: %v", err)
		}

		if journal == nil {
			t.Fatalf("Ошибка: журнал не создан")
		}

		if journal.NextID() != 1 {
			t.Errorf("Ошибка: значение следующего id (%d) не совпадает с ожидаемым (%d)", journal.NextID(), 1)
		}

		for range journal.Transactions() {
			t.Fatalf("Ошибка: в журнале есть транзакции!")
		}
	})

	t.Run("Загрузка повреждённого JSON", func(t *testing.T) {
		storage, filePath := setupTestStorage(t)

		originalData := []byte(`{"version: 1, "transactions": [`)
		err := os.WriteFile(filePath, originalData, 0o600)

		if err != nil {
			t.Fatalf("Ошибка записи файла: %v", err)
		}

		journal, err := storage.Load()

		if err == nil {
			t.Errorf("Ожидалась ошибка чтения файла")
		}

		if journal != nil {
			t.Errorf("Ожидался не созданный журнал")
		}

		data, err := os.ReadFile(filePath)

		if err != nil {
			t.Fatalf("Ошибка чтения файла: %v", err)
		}

		if !bytes.Equal(originalData, data) {
			t.Errorf("Содержимое повреждённого файла изменилось")
		}

	})
}

func TestJSONStorage_Save(t *testing.T) {
	t.Run("Сохранение и повторная загрузка журнала", func(t *testing.T) {
		storage, _ := setupTestStorage(t)

		originalJournal := tracker.NewJournal()

		transactionDTO := tracker.CreateTransactionDTO{
			TransactionType: tracker.TransactionTypeExpense,
			AmountKopecks:   12000,
			Category:        "category",
			Date:            time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
			Note:            "note",
		}

		firstID, err := originalJournal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка сохранения транзакции: %v", err)
		}

		originalTransaction, err := originalJournal.Get(firstID)

		if err != nil {
			t.Fatalf("Ошибка чтения транзакции: %v", err)
		}

		secondID, err := originalJournal.Add(transactionDTO)

		if err != nil {
			t.Fatalf("Ошибка сохранения транзакции: %v", err)
		}

		if err := originalJournal.Delete(secondID); err != nil {
			t.Fatalf("Ошибка удаления транзакции: %v", err)
		}

		if err := storage.Save(originalJournal); err != nil {
			t.Fatalf("Ошибка сохранения журнала: %v", err)
		}

		restoredJournal, err := storage.Load()

		if err != nil {
			t.Fatalf("Ошибка чтения файла: %v", err)
		}

		if restoredJournal == nil {
			t.Fatalf("Ошибка: журнал не создан")
		}

		if restoredJournal.NextID() != 3 {
			t.Errorf("Ошибка: значение следующего id (%d) не совпадает с ожидаемым (%d)", restoredJournal.NextID(), 3)
		}

		transactions := slices.Collect(restoredJournal.Transactions())

		if len(transactions) != 1 {
			t.Fatalf("Ошибка: количество транзакций (%d) не совпадает с ожидаемым (%d)", len(transactions), 1)
		}

		restoredTransaction := transactions[0]

		if originalTransaction != restoredTransaction {
			t.Errorf("Ошибка: оригинальная транзакция (%+v) не совпадает с восстановленной (%+v)", originalTransaction, restoredTransaction)
		}
	})

	t.Run("Ошибка сохранения", func(t *testing.T) {
		storage, filePath := setupTestStorage(t)

		err := os.Mkdir(filePath, 0o700)

		if err != nil {
			t.Fatalf("Ошибка сохранения тестовой директории: %v", err)
		}

		journal := tracker.NewJournal()

		err = storage.Save(journal)

		if err == nil {
			t.Fatalf("Ожидалась ошибка сохранения файла")
		}
	})
}

func setupTestStorage(t *testing.T) (*JSONStorage, string) {
	t.Helper()

	dir := t.TempDir()
	filePath := filepath.Join(dir, "transactions.json")
	storage := NewJSONStorage(filePath)

	return storage, filePath
}
