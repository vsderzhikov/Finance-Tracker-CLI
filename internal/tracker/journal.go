package tracker

import (
	"cmp"
	"errors"
	"iter"
	"maps"
	"slices"
)

var ErrTransactionNotFound = errors.New("транзакция не найдена")
var ErrInvalidDTOFormat = errors.New("ошибка формата DTO")
var ErrTransactionExists = errors.New("транзакция уже существует")

type Journal struct {
	transactions map[uint64]Transaction
	nextID       uint64
}

func (j *Journal) Transactions() iter.Seq[Transaction] {
	return maps.Values(j.transactions)
}

func (j *Journal) NextID() uint64 {
	return j.nextID
}

func NewJournal() *Journal {
	return &Journal{
		transactions: make(map[uint64]Transaction),
		nextID:       1,
	}
}

func RestoreJournal(transactions []Transaction, nextID uint64) (*Journal, error) {
	if nextID == 0 {
		return nil, ErrInvalidDTOFormat
	}

	journal := NewJournal()
	journal.nextID = nextID

	for _, transaction := range transactions {
		if transaction.ID == 0 || transaction.ID >= nextID {
			return nil, ErrInvalidDTOFormat
		}

		_, exists := journal.transactions[transaction.ID]

		if exists {
			return nil, ErrTransactionExists
		}

		transaction.Category = normalizeCategory(transaction.Category)
		transaction.Date = normalizeDate(transaction.Date)

		if err := transaction.Validate(); err != nil {
			return nil, err
		}

		journal.transactions[transaction.ID] = transaction
	}

	return journal, nil
}

func (j *Journal) Add(transactionDTO CreateTransactionDTO) (uint64, error) {
	transaction, err := NewTransaction(transactionDTO)

	if err != nil {
		return 0, err
	}

	transaction.ID = j.nextID
	j.transactions[transaction.ID] = *transaction
	j.nextID++

	return transaction.ID, nil
}

func (j *Journal) List(transactionFilter TransactionFilter) ([]Transaction, error) {
	transactions := make([]Transaction, 0)

	err := j.forEachMatching(transactionFilter, func(transaction Transaction) error {
		transactions = append(transactions, transaction)

		return nil
	})

	if err != nil {
		return nil, err
	}

	slices.SortFunc(transactions, func(a, b Transaction) int {
		resultCmp := b.Date.Compare(a.Date)

		if resultCmp == 0 {
			resultCmp = cmp.Compare(b.ID, a.ID)
		}

		return resultCmp
	})

	return transactions, nil
}

func (j *Journal) Categories() []string {
	categoriesSet := make(map[string]struct{})

	for _, transaction := range j.transactions {
		categoriesSet[transaction.Category] = struct{}{}
	}

	categories := make([]string, 0, len(categoriesSet))

	for key := range categoriesSet {
		categories = append(categories, key)
	}

	slices.Sort(categories)

	return categories
}

func (j *Journal) Summary(transactionFilter TransactionFilter) (*Summary, error) {
	summary := Summary{}

	categoryExpensesMap := make(map[string]int64)

	err := j.forEachMatching(transactionFilter, func(transaction Transaction) error {
		switch transaction.TransactionType {
		case TransactionTypeExpense:
			expenseKopecks, err := safeAdd(summary.ExpenseKopecks, transaction.AmountKopecks)

			if err != nil {
				return err
			}

			summary.ExpenseKopecks = expenseKopecks

			categoryExpensesMap[transaction.Category] += transaction.AmountKopecks
		case TransactionTypeIncome:
			incomeKopecks, err := safeAdd(summary.IncomeKopecks, transaction.AmountKopecks)

			if err != nil {
				return err
			}

			summary.IncomeKopecks = incomeKopecks
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	summary.BalanceKopecks = summary.IncomeKopecks - summary.ExpenseKopecks

	categoryExpenses := make([]CategoryExpense, 0, len(categoryExpensesMap))

	for category, amount := range categoryExpensesMap {
		categoryExpenses = append(categoryExpenses, CategoryExpense{Name: category, AmountKopecks: amount})
	}

	slices.SortFunc(categoryExpenses, func(a, b CategoryExpense) int {
		resultCmp := cmp.Compare(b.AmountKopecks, a.AmountKopecks)

		if resultCmp == 0 {
			resultCmp = cmp.Compare(a.Name, b.Name)
		}

		return resultCmp
	})

	summary.CategoryExpenses = categoryExpenses

	return &summary, nil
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

func (j *Journal) forEachMatching(transactionFilter TransactionFilter, callback func(Transaction) error) error {
	if transactionFilter.Category != nil {
		category := normalizeCategory(*transactionFilter.Category)
		transactionFilter.Category = &category
	}

	if transactionFilter.From != nil {
		from := normalizeDate(*transactionFilter.From)
		transactionFilter.From = &from
	}

	if transactionFilter.To != nil {
		to := normalizeDate(*transactionFilter.To)
		transactionFilter.To = &to
	}

	if err := transactionFilter.Validate(); err != nil {
		return err
	}

	for _, transaction := range j.transactions {
		if transactionFilter.Matches(transaction) {
			if err := callback(transaction); err != nil {
				return err
			}
		}
	}

	return nil
}
