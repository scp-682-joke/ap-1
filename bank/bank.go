package bank

import "fmt"

type TransactionType string

const (
	DepositTx  TransactionType = "DEPOSIT"
	WithdrawTx TransactionType = "WITHDRAW"
)

type Transaction struct {
	Type   TransactionType
	Amount float64
}

type BankAccount struct {
	Owner         string
	AccountNumber string
	Balance       float64
	history       []Transaction
}

func NewBankAccount(owner, accountNumber string, balance float64) *BankAccount {
	return &BankAccount{
		Owner:         owner,
		AccountNumber: accountNumber,
		Balance:       balance,
		history:       []Transaction{},
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Deposit amount must be positive.")
	}
	a.Balance += amount
	a.history = append(a.history, Transaction{Type: DepositTx, Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("Withdrawal amount must be positive.")
	}
	if amount > a.Balance {
		return fmt.Errorf("Insufficient funds.")
	}
	a.Balance -= amount
	a.history = append(a.history, Transaction{Type: WithdrawTx, Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) ProcessTransactions(txs []Transaction) []string {
	results := make([]string, 0, len(txs))
	for i, tx := range txs {
		var err error
		switch tx.Type {
		case DepositTx:
			err = a.Deposit(tx.Amount)
		case WithdrawTx:
			err = a.Withdraw(tx.Amount)
		default:
			err = fmt.Errorf("unknown transaction type %q", tx.Type)
		}

		if err != nil {
			results = append(results, fmt.Sprintf("Tx #%d (%s %.2f): FAILED — %v", i+1, tx.Type, tx.Amount, err))
		} else {
			results = append(results, fmt.Sprintf("Tx #%d (%s %.2f): OK (Balance: %.2f)", i+1, tx.Type, tx.Amount, a.Balance))
		}
	}
	return results
}

func (a *BankAccount) History() []Transaction {
	return a.history
}
