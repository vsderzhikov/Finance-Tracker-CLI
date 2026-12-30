package tracker

import "errors"

var ErrTransactionNotFound = errors.New("транзакция не найдена")

type Journal struct {
	transactions map[uint64]Transaction
	nextID       uint64
}

func NewJournal() *Journal {
	return &Journal{
		transactions: make(map[uint64]Transaction),
		nextID:       1,
	}
}

func (j *Journal) Add(transactionDTO CreateTransactionDTO) (uint64, error) {
	transaction, err := NewTransaction(transactionDTO)

	if err != nil {
		return 0, err
	}

	transaction.id = j.nextID
	j.transactions[transaction.id] = *transaction
	j.nextID++

	return transaction.id, nil
}

func (j *Journal) Get(id uint64) (Transaction, error) {
	transaction, ok := j.transactions[id]

	if !ok {
		return Transaction{}, ErrTransactionNotFound
	}

	return transaction, nil
}

func (j *Journal) Update(id uint64, dto UpdateTransactionDTO) error {
	transaction, err := j.Get(id)

	if err != nil {
		return err
	}

	if err := transaction.update(dto); err != nil {
		return err
	}

	j.transactions[id] = transaction

	return nil
}

func (j *Journal) Delete(id uint64) error {
	_, err := j.Get(id)

	if err != nil {
		return err
	}

	delete(j.transactions, id)

	return nil
}
