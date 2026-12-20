package bank

import (
	"bufio"
	"errors"
	"fmt"
	"math"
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
	transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder}
}

func validAmount(amount float64) bool {
	return !math.IsNaN(amount) && !math.IsInf(amount, 0) && amount > 0
}

func (a *BankAccount) Deposit(amount float64) error {
	if !validAmount(amount) {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if !validAmount(amount) {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) Transactions() []Transaction {
	return a.transactions
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil && line == "" {
		return "0"
	}
	return strings.TrimSpace(line)
}

func readAmount(reader *bufio.Reader) (float64, bool) {
	text := readLine(reader, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		fmt.Println("Error: invalid amount")
		return 0, false
	}
	return amount, true
}

func Run(reader *bufio.Reader) {
	account := NewBankAccount("KZ0001", "Nursultan Duisenbek")
	fmt.Println("=== Bank ===")
	for {
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back")
		choice := readLine(reader, "> ")
		switch choice {
		case "1":
			if amount, ok := readAmount(reader); ok {
				if err := account.Deposit(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Printf("Deposited %.2f\n", amount)
				}
			}
		case "2":
			if amount, ok := readAmount(reader); ok {
				if err := account.Withdraw(amount); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Printf("Withdrew %.2f\n", amount)
				}
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			history := account.Transactions()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range history {
				fmt.Printf("%d. %s %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
