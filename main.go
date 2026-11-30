package main

import (
	"fmt"
	"sync"
)

// (v1)
type User struct { //клинт банка
	mu      sync.Mutex //фича из ТЗ часть 4 (v4)
	ID      string     //айди
	Name    string     //имя
	Balance float64    //баланс
}

// (v2)
type Transaction struct { //платёжка типо?
	FromID string  //у кого снять
	ToID   string  //кому перевести
	Amount float64 //сколько перевести
}

// (v2)
type PaymentSystem struct { //типо банк сам?
	Users            map[string]*User //мапа с юзерами
	TransactionQueue []Transaction    //слайс транзакций
}

/*===========================================================================================================================================================================*/

// Добавляем пользователя в список (v2)
func (ps *PaymentSystem) AddUser(u *User) {
	if ps.Users == nil {
		ps.Users = make(map[string]*User)
	}
	ps.Users[u.ID] = u
	fmt.Printf("User with ID: %s was successfully added to the bank!\n", u.ID)
}

// Добавляем транзакцию в очередь (в слайс из структур Transaction) (v2)
func (ps *PaymentSystem) AddTransaction(t Transaction) {
	ps.TransactionQueue = append(ps.TransactionQueue, t)
}

// вычисляем существующие ID и проводим операцию (v2)
func (ps *PaymentSystem) ProcessingTransactions(t Transaction) error {
	fromUser, ok := ps.Users[t.FromID]
	if !ok {
		return fmt.Errorf("sender unfound ID: %s", t.FromID)
	}

	toUser, ok := ps.Users[t.ToID]
	if !ok {
		return fmt.Errorf("recipient unfound ID: %s", t.ToID)
	}

	if err := fromUser.Withdraw(t.Amount); err != nil {
		return err
	}

	toUser.Deposit(t.Amount)
	return nil
}

// пополнение (v1)
func (u *User) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Printf("❌ Invalid deposit amount for %s: %.2f (must be > 0)\n", u.Name, amount) // проверка на отрицтальное число
		return
	}
	u.mu.Lock()         // (v4)
	defer u.mu.Unlock() // (v4)
	u.Balance += amount
	fmt.Printf("💲 %s deposited funds. New balance: %.2f\n", u.Name, u.Balance)
}

// списывание (v1)
func (u *User) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("invalid withdrawal amount for %s: %.2f (must be > 0)", u.Name, amount) // проверка на отрицтальное число
	}
	u.mu.Lock()         // (v4)
	defer u.mu.Unlock() // (v4)
	if u.Balance < amount {
		return fmt.Errorf("insufficient funds for %s: tried to withdraw %.2f, balance is %.2f", u.Name, amount, u.Balance)
	}
	u.Balance -= amount
	fmt.Printf("💲 %s withdrew funds. New balance: %.2f\n", u.Name, u.Balance)
	return nil
}

// worker для обработки транзакций (v3)
func (ps *PaymentSystem) Worker(ch <-chan Transaction, wg *sync.WaitGroup) {
	defer wg.Done()

	for t := range ch {
		if err := ps.ProcessingTransactions(t); err != nil {
			fmt.Printf("❌ Transaction error (%s -> %s, %.2f): %v\n", t.FromID, t.ToID, t.Amount, err)
		}
	}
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

	/*======== часть 2 ============================================================== */
	fmt.Println("----------- Part 2 (v2) ON -----------------------------------------------------------------------------------------------------------------------")
	ps := &PaymentSystem{
		Users: make(map[string]*User),
	}

	ps.AddUser(user1)
	ps.AddUser(user2)

	fmt.Println("Create Transaction from ID:1 to ID:2 - and add this to bank")
	ps.AddTransaction(Transaction{
		FromID: "1",
		ToID:   "2",
		Amount: 1000,
	})

	fmt.Println("Create Transaction from ID:2 to ID:1 - and add this to bank")
	ps.AddTransaction(Transaction{
		FromID: "2",
		ToID:   "1",
		Amount: 2700,
	})

	fmt.Println("----------- Part 2 (v2) OFF ---------------------------------------------------------------------------------------------------------------------")

	/*======== часть 3 ============================================================== */
	fmt.Println("----------- Part 3 (v3) ON -----------------------------------------------------------------------------------------------------------------------")

	ch := make(chan Transaction, len(ps.TransactionQueue))

	var wg sync.WaitGroup
	workersCount := 3 // из ТЗ: должно быть три воркера

	for i := 0; i < workersCount; i++ { //из ТЗ: "запустить горутинами трёх работников в цикле"
		wg.Add(1)
		go ps.Worker(ch, &wg)
	}

	for _, t := range ps.TransactionQueue {
		ch <- t
	}

	close(ch)
	wg.Wait()

	fmt.Printf("Results: %+v and %+v\n", user1, user2)
	fmt.Println("----------- Part 3 (v3) OFF ---------------------------------------------------------------------------------------------------------------------")

	/*======== часть 4 ============================================================== */
	fmt.Println("----------- Part 4 (v4) ON ---------------------------------------------------------------------------------------------------------------------")
	duck := `
      __
    <(o )___
     ( ._> /
      ` + "`----_Nothing for print_--'" + `
`
	fmt.Println(duck)
	fmt.Println("----------- Part 4 (v4) ON ---------------------------------------------------------------------------------------------------------------------")
}
