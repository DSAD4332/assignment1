package bank

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance %.2f, requested %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"Withdrawal", amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readAmount(sc *bufio.Scanner) (float64, error) {
	fmt.Print("Amount: ")
	if !sc.Scan() {
		return 0, errors.New("no input")
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(sc.Text()), 64)
	if err != nil {
		return 0, errors.New("invalid number")
	}
	return amount, nil
}

func RunMenu(sc *bufio.Scanner) {
	acc := NewBankAccount("KZ0001", "Account Holder")
	for {
		fmt.Println("\n=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			amount, err := readAmount(sc)
			if err == nil {
				err = acc.Deposit(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			amount, err := readAmount(sc)
			if err == nil {
				err = acc.Withdraw(amount)
			}
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			if len(acc.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range acc.Transactions {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
