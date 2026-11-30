package main

import (
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

// Пополнение (v1)
func (u *User) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Printf("❌ Invalid deposit amount for %s: %.2f (must be > 0)\n", u.Name, amount) // проверка на отрицтальное число
		return
	}

	u.Balance += amount
	fmt.Printf("💲 %s deposited funds. New balance: %.2f\n", u.Name, u.Balance)
}

// списывание (v1)
func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid withdrawal amount for %s: %.2f (must be > 0)", u.Name, amount)
	}

	if u.Balance < amount {
		return fmt.Errorf("insufficient funds for %s: tried to withdraw %.2f, balance is %.2f", u.Name, amount, u.Balance) // проверка на отрицательное число
	}
	u.Balance -= amount
	fmt.Printf("💲 %s withdrew funds. New balance: %.2f\n", u.Name, u.Balance)
	return nil
}

func main() {
	/*======== часть 1 ============================================================== */
	fmt.Println("----------- Part 1 (v1) ON ----------------------------------------------------------------------------------------------------------------------")

	user1 := &User{ID: "1", Name: "Sebastian", Balance: 668}
	user2 := &User{ID: "2", Name: "Julian", Balance: 1}

	fmt.Printf("Created %s; ID: %s; With balance: %.2f\n", user1.Name, user1.ID, user1.Balance)
	fmt.Printf("Created %s; ID: %s; With balance: %.2f\n", user2.Name, user2.ID, user2.Balance)

	user1.Deposit(1222)
	user1.Deposit(-100)

	if err := user1.Withdraw(-150); err != nil {
		fmt.Println("❌💲 Withdrawal failed:", err)
	}

	if err := user1.Withdraw(1600); err != nil {
		fmt.Println("❌💲 Withdrawal failed:", err)
	}
	if err := user1.Withdraw(160_080.99); err != nil {
		fmt.Println("❌💲 Withdrawal failed:", err)
	}
	user2.Deposit(8800)

	if err := user2.Withdraw(3535); err != nil {
		fmt.Println("❌💲 Withdrawal failed:", err)
	}
	fmt.Printf("Results: %s (%.2f) and %s (%.2f)\n", user1.Name, user1.Balance, user2.Name, user2.Balance)

	fmt.Println("----------- Part 1 (v1) OFF --------------------------------------------------------------------------------------------------------------------- ")
}
