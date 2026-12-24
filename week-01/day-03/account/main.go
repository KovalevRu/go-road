package main


import (
	"errors"
	"fmt"
)



type Account struct {
	ID int64
	Owner string
	BalanceKopecks int64
	Blocked bool
}


func main() {
	

	acc := NewAccount(1, "Alex") // здесь всё окей

	fmt.Println(Deposit(nil, 100)) // здесь должна быть ошибка без паники
	
	Deposit(acc, 1000) 
	fmt.Println(acc.BalanceKopecks) // Баланс 1000

	fmt.Println(Deposit(acc, -50)) // Баланс должен быть всё также 1000
	fmt.Println(acc.BalanceKopecks)

	tryDepositByValue(*acc, 574)
	fmt.Println(acc.BalanceKopecks) // ожидаем также 1000

	Withdraw(acc, 400)
	fmt.Println(acc.BalanceKopecks) // Ожидаем 600

	fmt.Println(Withdraw(acc, 100000)) // ожидаем ошибку
	fmt.Println(acc.BalanceKopecks) // Ожидаем 600

	
	Block(acc)
	fmt.Println(Withdraw(acc, 100)) // ошибка бана

	Block(nil) // Ошибка Аккаунт не существует.
}




func NewAccount(ID int64, owner string) *Account {
	acc := Account{ID, owner, 0, false}
	return &acc
}

func Deposit(a *Account, amount int64) error {
	if a == nil {
		return errors.New("Аккаунта не существует.")
	}

	if a.Blocked {
		return errors.New("Аккаунт заблокирован.")
	}

	if amount <= 0 {
		return errors.New("Нельзя пополнить счет на нулевое или отрицательное значение.")
	}

	a.BalanceKopecks += amount
	return nil
}

func tryDepositByValue(a Account, amount int64) error { // Посмотреть, что исходный объект не изменится.

	if a.Blocked {
		return errors.New("Аккаунт заблокирован.")
	}

	if amount <= 0 {
		return errors.New("Нельзя пополнить счет на нулевое или отрицательное значение.")
	}

	a.BalanceKopecks += amount
	return nil
}

func Withdraw(a *Account, amount int64) error {
	if a == nil {
		return errors.New("Аккаунта не существует.")
	}

	if a.Blocked {
		return errors.New("Аккаунт заблокирован.")
	}

	if amount <= 0 {
		return errors.New("Нельзя снять с счета нулевое или отрицательное значение.")
	}

	if amount > a.BalanceKopecks {
		return errors.New("Недостаточно средств.")
	}

	a.BalanceKopecks -= amount
	return nil
}

func Block(a *Account) {
	if a != nil {
		a.Blocked = true
	}
}