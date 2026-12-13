package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// Transaction records a single successful deposit or withdrawal.
type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
}

// BankAccount simulates a bank account with balance and transaction history.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates a new BankAccount with the given details and initial balance.
func NewBankAccount(accountNumber, holderName string, initialBalance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       initialBalance,
		Transactions:  make([]Transaction, 0),
	}
}

// Deposit adds a positive amount to the account balance and records the transaction.
func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:         "DEPOSIT",
		Amount:       amount,
		BalanceAfter: b.Balance,
	})
	return nil
}

// Withdraw subtracts a positive amount up to the current balance and records the transaction.
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > b.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", b.Balance)
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, Transaction{
		Type:         "WITHDRAW",
		Amount:       amount,
		BalanceAfter: b.Balance,
	})
	return nil
}

// GetBalance returns the current account balance.
func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

func promptLine(scanner *bufio.Scanner, label string) (string, bool) {
	fmt.Print(label)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// RunMenu runs the interactive console menu for the bank account simulation.
func RunMenu(scanner *bufio.Scanner) {
	account := NewBankAccount("KZ00123456", "Nodir", 0)

	for {
		fmt.Printf("\n=== Bank Account (%s - %s) ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice, ok := promptLine(scanner, "> ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			amtStr, ok := promptLine(scanner, "Amount to deposit: ")
			if !ok {
				return
			}
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}
		case "2":
			amtStr, ok := promptLine(scanner, "Amount to withdraw: ")
			if !ok {
				return
			}
			amount, err := strconv.ParseFloat(amtStr, 64)
			if err != nil {
				fmt.Println("Error: invalid amount")
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Withdrew %.2f. New balance: %.2f\n", amount, account.GetBalance())
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			for i, tx := range account.Transactions {
				fmt.Printf("%d. %-8s %.2f (balance: %.2f)\n", i+1, tx.Type, tx.Amount, tx.BalanceAfter)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option. Please choose 0-4.")
		}
	}
}
