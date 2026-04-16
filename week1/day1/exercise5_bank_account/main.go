package main

import (
	"errors"
	"fmt"
)

// ==================== Exercise 5: Bank Account System ====================

// ---- Custom Error ----

type InsufficientFundsError struct {
	AccountID string
	Balance   float64
	Amount    float64
}

func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf("account %s: insufficient funds (balance=%.2f, requested=%.2f)",
		e.AccountID, e.Balance, e.Amount)
}

// ---- Base Account ----

type BaseAccount struct {
	ID      string
	Name    string
	Balance float64
}

func (a *BaseAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive, got %.2f", amount)
	}
	a.Balance += amount
	return nil
}

func (a *BaseAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount must be positive, got %.2f", amount)
	}
	if amount > a.Balance {
		return &InsufficientFundsError{
			AccountID: a.ID,
			Balance:   a.Balance,
			Amount:    amount,
		}
	}
	a.Balance -= amount
	return nil
}

func (a *BaseAccount) String() string {
	return fmt.Sprintf("Account{id=%s, name=%s, balance=%.2f}", a.ID, a.Name, a.Balance)
}

// ---- Savings Account (embeds BaseAccount) ----

type SavingsAccount struct {
	BaseAccount  // embedding: "inherits" ID, Name, Balance, Deposit, Withdraw
	InterestRate float64
}

func (s *SavingsAccount) ApplyInterest() {
	interest := s.Balance * s.InterestRate
	s.Balance += interest
	fmt.Printf("  Applied %.2f%% interest: +%.2f\n", s.InterestRate*100, interest)
}

func (s *SavingsAccount) String() string {
	return fmt.Sprintf("SavingsAccount{id=%s, name=%s, balance=%.2f, rate=%.1f%%}",
		s.ID, s.Name, s.Balance, s.InterestRate*100)
}

// ---- Transfer between accounts ----

func Transfer(from, to *BaseAccount, amount float64) error {
	if err := from.Withdraw(amount); err != nil {
		return fmt.Errorf("transfer from %s: %w", from.ID, err)
	}
	if err := to.Deposit(amount); err != nil {
		// Rollback: return money to sender
		from.Deposit(amount)
		return fmt.Errorf("transfer to %s: %w", to.ID, err)
	}
	return nil
}

func main() {
	// ---- Create accounts ----
	alice := &BaseAccount{ID: "A001", Name: "Alice", Balance: 1000}
	bob := &BaseAccount{ID: "A002", Name: "Bob", Balance: 500}
	savings := &SavingsAccount{
		BaseAccount:  BaseAccount{ID: "S001", Name: "Alice Savings", Balance: 5000},
		InterestRate: 0.05,
	}

	fmt.Println("=== Initial State ===")
	fmt.Printf("  %s\n", alice)
	fmt.Printf("  %s\n", bob)
	fmt.Printf("  %s\n", savings)

	// ---- Deposit ----
	fmt.Println("\n=== Deposit ===")
	alice.Deposit(500)
	fmt.Printf("  Alice deposited 500: %s\n", alice)

	// ---- Withdraw (success) ----
	fmt.Println("\n=== Withdraw (success) ===")
	bob.Withdraw(200)
	fmt.Printf("  Bob withdrew 200: %s\n", bob)

	// ---- Withdraw (insufficient funds) ----
	fmt.Println("\n=== Withdraw (insufficient funds) ===")
	err := bob.Withdraw(999)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)

		// Use errors.As to extract details
		var ife *InsufficientFundsError
		if errors.As(err, &ife) {
			fmt.Printf("  Extracted: balance=%.2f, requested=%.2f, shortfall=%.2f\n",
				ife.Balance, ife.Amount, ife.Amount-ife.Balance)
		}
	}

	// ---- Transfer ----
	fmt.Println("\n=== Transfer ===")
	err = Transfer(alice, bob, 300)
	if err != nil {
		fmt.Printf("  Error: %v\n", err)
	} else {
		fmt.Printf("  Alice → Bob: 300\n")
		fmt.Printf("  %s\n", alice)
		fmt.Printf("  %s\n", bob)
	}

	// ---- Savings: interest ----
	fmt.Println("\n=== Savings Account Interest ===")
	fmt.Printf("  Before: %s\n", savings)
	savings.ApplyInterest()
	fmt.Printf("  After:  %s\n", savings)

	// Savings uses embedded Withdraw (same InsufficientFundsError)
	fmt.Println("\n=== Savings Withdraw (embedded method) ===")
	err = savings.Withdraw(100)
	if err == nil {
		fmt.Printf("  Withdrew 100 from savings: %s\n", savings)
	}
}
