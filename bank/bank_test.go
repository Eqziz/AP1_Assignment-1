package bank

import "testing"

func TestBankAccountOperationsAndHistory(t *testing.T) {
	acc := NewBankAccount("KZ001", "Nodir", 100)

	// Invalid deposits must fail and not be recorded
	if err := acc.Deposit(0); err == nil {
		t.Fatal("expected error for 0 deposit, got nil")
	}
	if err := acc.Deposit(-50); err == nil {
		t.Fatal("expected error for negative deposit, got nil")
	}

	// Valid deposit
	if err := acc.Deposit(50); err != nil {
		t.Fatalf("unexpected error on deposit: %v", err)
	}
	if acc.GetBalance() != 150 {
		t.Fatalf("expected balance 150, got %.2f", acc.GetBalance())
	}

	// Invalid withdrawals must fail and not be recorded
	if err := acc.Withdraw(0); err == nil {
		t.Fatal("expected error for 0 withdrawal, got nil")
	}
	if err := acc.Withdraw(200); err == nil {
		t.Fatal("expected error for overdraft withdrawal, got nil")
	}

	// Valid withdrawal
	if err := acc.Withdraw(40); err != nil {
		t.Fatalf("unexpected error on withdrawal: %v", err)
	}
	if acc.GetBalance() != 110 {
		t.Fatalf("expected balance 110, got %.2f", acc.GetBalance())
	}

	// Only the 2 successful operations should be in history
	if len(acc.Transactions) != 2 {
		t.Fatalf("expected 2 transactions in history, got %d", len(acc.Transactions))
	}
	if acc.Transactions[0].Type != "DEPOSIT" || acc.Transactions[1].Type != "WITHDRAW" {
		t.Fatalf("unexpected transaction types: %+v", acc.Transactions)
	}
}
