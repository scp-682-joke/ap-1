package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"ap-1/bank"
	"ap-1/company"
	"ap-1/library"
	Shapes "ap-1/shapes"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	lib := library.NewLibrary()
	comp := company.NewCompany("Acme Corp")
	account := bank.NewBankAccount("Alice", "123456789", 1000.0)

	// Seed sample data
	_ = lib.AddBook("B001", "The Go Programming Language", "Alan A. A. Donovan")
	_ = comp.AddEmployee(101, company.FullTimeEmployee{
		ID:     101,
		Name:   "Jane Doe",
		Role:   "Backend Engineer",
		Salary: 4500,
	})
	_ = comp.AddEmployee(102, company.PartTimeEmployee{
		ID:          102,
		Name:        "John Smith",
		Role:        "QA Assistant",
		HourlyRate:  25,
		HoursWorked: 60,
	})

	for {
		fmt.Println("\n=== Assignment 1 Menu ===")
		fmt.Println("1. Library: Add Book")
		fmt.Println("2. Library: Borrow Book")
		fmt.Println("3. Library: Return Book")
		fmt.Println("4. Library: List Available Books")
		fmt.Println("5. Shapes: Demo Interface")
		fmt.Println("6. Company: Add Employee")
		fmt.Println("7. Company: List Employees")
		fmt.Println("8. Bank: Console Menu")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		switch readLine(reader) {
		case "1":
			fmt.Print("ID: ")
			id := readLine(reader)
			fmt.Print("Title: ")
			title := readLine(reader)
			fmt.Print("Author: ")
			author := readLine(reader)
			if err := lib.AddBook(id, title, author); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Book added.")
			}
		case "2":
			fmt.Print("Book ID: ")
			if ok := lib.BorrowBook(readLine(reader)); !ok {
				fmt.Println("Error: book unavailable or not found.")
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			fmt.Print("Book ID: ")
			if ok := lib.ReturnBook(readLine(reader)); !ok {
				fmt.Println("Error: book not found or not borrowed.")
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			for _, b := range lib.ListAvailableBooks() {
				fmt.Printf("  [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}
		case "5":
			runShapesDemo()
		case "6":
			addEmployeeMenu(reader, comp)
		case "7":
			fmt.Printf("--- %s Employees ---\n", comp.Name)
			for _, line := range comp.ListEmployees() {
				fmt.Println(" ", line)
			}
		case "8":
			bankMenu(reader, account)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func addEmployeeMenu(reader *bufio.Reader, comp *company.Company) {
	fmt.Print("Employee ID (uint64): ")
	id, err := strconv.ParseUint(readLine(reader), 10, 64)
	if err != nil {
		fmt.Println("Invalid ID.")
		return
	}
	fmt.Print("Name: ")
	name := readLine(reader)
	fmt.Print("Role: ")
	role := readLine(reader)
	fmt.Print("Type (1 = Full-Time, 2 = Part-Time): ")
	empType := readLine(reader)

	switch empType {
	case "1":
		fmt.Print("Monthly Salary: ")
		salary, err := strconv.ParseFloat(readLine(reader), 64)
		if err != nil {
			fmt.Println("Invalid salary.")
			return
		}
		err = comp.AddEmployee(id, company.FullTimeEmployee{
			ID: id, Name: name, Role: role, Salary: salary,
		})
		reportErr(err, "Full-time employee added.")
	case "2":
		fmt.Print("Hourly Rate: ")
		rate, err := strconv.ParseFloat(readLine(reader), 64)
		if err != nil {
			fmt.Println("Invalid hourly rate.")
			return
		}
		fmt.Print("Hours Worked: ")
		hours, err := strconv.ParseFloat(readLine(reader), 64)
		if err != nil {
			fmt.Println("Invalid hours.")
			return
		}
		err = comp.AddEmployee(id, company.PartTimeEmployee{
			ID: id, Name: name, Role: role, HourlyRate: rate, HoursWorked: hours,
		})
		reportErr(err, "Part-time employee added.")
	default:
		fmt.Println("Invalid employee type.")
	}
}

func bankMenu(reader *bufio.Reader, account *bank.BankAccount) {
	for {
		fmt.Printf("\n--- Bank Account (%s) | Balance: $%.2f ---\n", account.Owner, account.GetBalance())
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check Balance")
		fmt.Println("4. Process Sample Batch Transactions (Slice)")
		fmt.Println("5. Show Transaction History")
		fmt.Println("0. Back to Main Menu")
		fmt.Print("Choose an option: ")

		switch readLine(reader) {
		case "1":
			fmt.Print("Amount: ")
			amt, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			reportErr(account.Deposit(amt), "Deposit successful.")
		case "2":
			fmt.Print("Amount: ")
			amt, err := strconv.ParseFloat(readLine(reader), 64)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			reportErr(account.Withdraw(amt), "Withdrawal successful.")
		case "3":
			fmt.Printf("Current balance: $%.2f\n", account.GetBalance())
		case "4":
			batch := []bank.Transaction{
				{Type: bank.DepositTx, Amount: 250},
				{Type: bank.WithdrawTx, Amount: 75},
				{Type: bank.WithdrawTx, Amount: 999999}, // tests insufficient funds
			}
			for _, msg := range account.ProcessTransactions(batch) {
				fmt.Println(" ", msg)
			}
		case "5":
			for i, tx := range account.History() {
				fmt.Printf("  %d. %-8s $%.2f\n", i+1, tx.Type, tx.Amount)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid option.")
		}
	}
}

func runShapesDemo() {
	shapes := []Shapes.Shape{
		Shapes.Rectangle{Width: 4, Height: 6},
		Shapes.Circle{Radius: 3},
		Shapes.Square{Side: 5},
		Shapes.Triangle{SideA: 3, SideB: 4, SideC: 5},
	}
	for _, s := range shapes {
		fmt.Printf("%-18T | Area: %6.2f | Perimeter: %6.2f\n", s, s.Area(), s.Perimeter())
	}
}

func reportErr(err error, okMsg string) {
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println(okMsg)
	}
}

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
