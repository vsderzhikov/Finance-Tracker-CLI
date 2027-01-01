package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/vsderzhikov/Finance-Tracker-CLI/internal/tracker"
)

const storageVersion = 1

var ErrUnsupportedStorageVersion = errors.New("неверная версия хранилища")
var ErrInvalidStorageFormat = errors.New("ошибка формата данных")

type JSONStorage struct {
	filePath string
}

type transactionJSON struct {
	ID            uint64                  `json:"id"`
	Type          tracker.TransactionType `json:"type"`
	AmountKopecks int64                   `json:"amount_kopecks"`
	Category      string                  `json:"category"`
	Date          string                  `json:"date"`
	Note          string                  `json:"note"`
}

type storageJSONData struct {
	Version      int               `json:"version"`
	Transactions []transactionJSON `json:"transactions"`
	NextID       uint64            `json:"next_id"`
}

func NewJSONStorage(filePath string) *JSONStorage {
	return &JSONStorage{
		filePath: filePath,
	}
}

func (s *JSONStorage) Load() (*tracker.Journal, error) {
	data, err := os.ReadFile(s.filePath)

	if errors.Is(err, os.ErrNotExist) {
		return tracker.NewJournal(), nil
	}

	if err != nil {
		return nil, err
	}

	var storage storageJSONData

	err = json.Unmarshal(data, &storage)
	if err != nil {
		return nil, err
	}

	if storage.Version != storageVersion {
		return nil, ErrUnsupportedStorageVersion
	}

	if storage.Transactions == nil {
		return nil, ErrInvalidStorageFormat
	}

	transactions := make([]tracker.Transaction, 0, len(storage.Transactions))

	for _, transactionJson := range storage.Transactions {
		date, err := time.Parse(time.DateOnly, transactionJson.Date)

		if err != nil {
			return nil, err
		}

		transaction := tracker.Transaction{
			ID:              transactionJson.ID,
			TransactionType: transactionJson.Type,
			AmountKopecks:   transactionJson.AmountKopecks,
			Category:        transactionJson.Category,
			Date:            date,
			Note:            transactionJson.Note,
		}

		transactions = append(transactions, transaction)
	}

	return tracker.RestoreJournal(transactions, storage.NextID)
}

func (s *JSONStorage) Save(journal *tracker.Journal) error {
	transactionsJSON := make([]transactionJSON, 0)

	for transaction := range journal.Transactions() {
		transactionStorage := transactionJSON{
			ID:            transaction.ID,
			Type:          transaction.TransactionType,
			AmountKopecks: transaction.AmountKopecks,
			Category:      transaction.Category,
			Date:          transaction.Date.Format(time.DateOnly),
			Note:          transaction.Note,
		}

		transactionsJSON = append(transactionsJSON, transactionStorage)
	}

	storage := storageJSONData{
		Version:      storageVersion,
		Transactions: transactionsJSON,
		NextID:       journal.NextID(),
	}

	data, err := json.Marshal(storage)

	if err != nil {
		return err
	}

	dir := filepath.Dir(s.filePath)

	err = os.MkdirAll(dir, 0750)

	if err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, "transactions-*.tmp")

	if err != nil {
		return err
	}

	defer os.Remove(f.Name())

	_, writeErr := f.Write(data)
	closeErr := f.Close()

	if writeErr != nil {
		return writeErr
	}

	if closeErr != nil {
		return closeErr
	}

	return os.Rename(f.Name(), s.filePath)
}
