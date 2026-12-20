# Assignment 1 – Go Basics

Go module with four small packages: `library`, `shapes`, `company`, `bank`.
`main.go` shows a top-level menu where you choose which exercise to run.

## How to run

```
go run .
go vet ./...
```

Main menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit.

## Sample sessions

### Library (menu 1)

```
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
> 2
ID: B1
Book borrowed.
> 4
No available books.
```

### Shapes (menu 2)

```
=== Shapes ===
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Company (menu 3)

```
=== Company ===
Error: employee with ID 2 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 450000.00
Part-time | ID: 2 | Name: Daniyar | Hourly rate: 2500.00 | Hours: 60.0 | Pay: 150000.00
```

### Bank (menu 4)

```
=== Bank ===
1. Deposit 2. Withdraw 3. Balance 4. Transaction history 0. Back
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 2
Amount: 500
Error: insufficient funds: balance is 0.00
> 1
Amount: 100
Deposited 100.00
> 2
Amount: 40
Withdrew 40.00
> 4
1. Deposit 100.00
2. Withdrawal 40.00
```
