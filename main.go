package main

import (
	"fmt"
)

type User struct {
	ID      string
	Name    string
	Balance float64
}

// Adds the specified amount to the user's balance.
func (u *User) Deposit(amount float64) {
	u.Balance += amount
	fmt.Printf("💲 %s deposited funds. New balance: %.2f\n", u.Name, u.Balance)
}

// Deducts the specified amount if funds are sufficient.
func (u *User) Withdraw(amount float64) error {
	if u.Balance < amount {
		return fmt.Errorf("insufficient funds for %s: tried to withdraw %.2f, balance is %.2f", u.Name, amount, u.Balance)
	}
	u.Balance -= amount
	fmt.Printf("💲 %s withdrew funds. New balance: %.2f\n", u.Name, u.Balance)
	return nil
}

func main() {
	user1 := &User{ID: "1", Name: "Sebastian", Balance: 668}
	user2 := &User{ID: "2", Name: "Julian", Balance: 1}

	user1.Deposit(242)
	user1.Deposit(1222)

	if err := user1.Withdraw(1600); err != nil {
		fmt.Println("💲 Withdrawal failed:", err)
	}

	if err := user1.Withdraw(160_080.99); err != nil {
		fmt.Println("💲 Withdrawal failed:", err)
	}

	user2.Deposit(8800)
	user2.Deposit(555)

	if err := user2.Withdraw(3535); err != nil {
		fmt.Println("💲 Withdrawal failed:", err)
	}

	if err := user2.Withdraw(999_999.66); err != nil {
		fmt.Println("💲 Withdrawal failed:", err)
	}

	fmt.Printf("Results: %+v\n", *user1)
	fmt.Printf("Results: %+v\n", *user2)

}
