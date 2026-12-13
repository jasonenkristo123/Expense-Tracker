package validator

import "gofund/internal/domain"



func IsTransactionTypeValid(types string) bool {
	switch types {
		case string(domain.TransactionExpense), string(domain.TransactionIncome):
			return true
	}

	return false
}