# Assignment 1 – Go Basics

One Go module with four packages (`library`, `shapes`, `company`, `bank`) wired together through a top-level console menu in `main.go`.

## How to Run

From the `assignment1/` directory:

```bash
go run .
```

To run all unit tests and static checks:

```bash
go test ./...
go vet ./...
```

## Sample Sessions

### 1. Library

```text
=== AP1 Assignment 1 – Go Basics ===
1. Library  2. Shapes  3. Company  4. Bank  0. Exit
> 1

=== Library ===
1. Add book  2. Borrow  3. Return  4. List available  0. Back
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
> 3
ID: B1
Book returned.
> 4
- [B1] The Go Programming Language by Donovan
> 0
```

### 2. Shapes

```text
> 2

=== Shapes ===
Rectangle area: 12.00 perimeter: 14.00
Circle    area: 3.14 perimeter: 6.28
Square    area: 4.00 perimeter: 8.00
Triangle  area: 6.00 perimeter: 12.00
```

### 3. Company

```text
> 3

=== Company ===
1. Add full-time employee  2. Add part-time employee  3. List employees  0. Back
> 3
[Full-Time] ID: 1 | Name: Alice Johnson | Monthly Salary: 4500.00
[Part-Time] ID: 2 | Name: Bob Smith | Rate: 25.00/hr | Hours: 80.0 | Pay: 2000.00
> 1
ID: 1
Name: Duplicate
Monthly salary: 3000
Error: employee with ID 1 already exists
> 0
```

### 4. Bank

```text
> 4

=== Bank Account (KZ00123456 - Nodir) ===
1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back
> 1
Amount to deposit: 0
Error: deposit amount must be greater than 0
> 1
Amount to deposit: 250
Deposited 250.00. New balance: 250.00
> 2
Amount to withdraw: 400
Error: insufficient funds: balance is 250.00
> 2
Amount to withdraw: 100
Withdrew 100.00. New balance: 150.00
> 4
1. DEPOSIT  250.00 (balance: 250.00)
2. WITHDRAW 100.00 (balance: 150.00)
> 0
```
