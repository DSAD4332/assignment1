# Assignment 1 – Go Basics

Four small packages (`library`, `shapes`, `company`, `bank`) and a top-level menu in `main.go`.

## How to run

```
go run .
go vet ./...
```

Before running, replace `username` in `go.mod` and in the imports of `main.go` with your own username.

Menu: `1` Library, `2` Shapes, `3` Company, `4` Bank, `0` Exit. Inside Library and Bank, `0` goes back.

## Sample sessions

### Library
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
Title: x
Author: y
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### Shapes
```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Company
```
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 3200.00
Part-time | ID: 2 | Name: Dana | Rate: 12.50 | Hours: 80.0 | Pay: 1000.00
```

### Bank
```
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 2
Amount: 50
Error: insufficient funds: balance 0.00, requested 50.00
> 1
Amount: 100
Deposit successful.
> 2
Amount: 30
Withdrawal successful.
> 3
Balance: 70.00
> 4
1. Deposit 100.00
2. Withdrawal 30.00
```
