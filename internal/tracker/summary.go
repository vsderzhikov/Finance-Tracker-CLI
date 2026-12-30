package tracker

import (
	"errors"
	"math"
)

var ErrAmountOverflow = errors.New("переполнение суммы")

func safeAdd(total, amount int64) (int64, error) {
	if total > math.MaxInt64-amount {
		return 0, ErrAmountOverflow
	}

	return total + amount, nil
}

type CategoryExpense struct {
	Name          string
	AmountKopecks int64
}

type Summary struct {
	IncomeKopecks    int64
	ExpenseKopecks   int64
	BalanceKopecks   int64
	CategoryExpenses []CategoryExpense
}
