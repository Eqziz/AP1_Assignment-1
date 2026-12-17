# Design Decisions

## 1. Map in `Library` vs. Slice in `BankAccount`
In `library/library.go`, `Library.books` is a `map[string]Book` keyed by `Book.ID`, which gives $O(1)$ average-time lookups in `AddBook`, `BorrowBook`, and `ReturnBook` when checking whether an ID exists or updating `IsBorrowed`. In `bank/bank.go`, `BankAccount.Transactions` is a `[]Transaction` slice because transactions are append-only events whose chronological order matters and that are read sequentially in `RunMenu`. If we swapped them, `Library` would have to linearly scan a slice on every add, borrow, and return to find a book ID. Conversely, storing transactions in a map would lose insertion order and require extra sorting keys just to print the history in the order operations happened.

## 2. Pointer Receiver Method
In `bank/bank.go`, `Deposit(amount float64) error` (as well as `Withdraw` and `Library.BorrowBook`) must use a pointer receiver `(b *BankAccount)` because it mutates `b.Balance` and appends to `b.Transactions`. If `Deposit` used a value receiver `(b BankAccount)`, Go would pass a copy of the `BankAccount` struct into the method, so adding `amount` to `b.Balance` and appending to `b.Transactions` would only modify the local copy. As a result, calling `acc.GetBalance()` afterwards would still return the old balance, and `acc.Transactions` would remain unchanged. This is verified in `bank/bank_test.go` (`TestBankAccountOperationsAndHistory`), where `acc.Deposit(50)` updates `acc.GetBalance()` to `150` and increases `len(acc.Transactions)`.

## 3. Polymorphism in `Company.ListEmployees`
In `company/company.go`, `Company.employees` is a `map[uint64]Employee`, where `Employee` is an interface requiring `GetDetails() string`. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails()`, so values of either concrete struct can be stored in the same map. Inside `ListEmployees()`, the loop calls `c.employees[id].GetDetails()` on the interface value without type assertions or `switch` statements. Go's runtime interface dispatch automatically invokes `FullTimeEmployee.GetDetails()` or `PartTimeEmployee.GetDetails()` depending on the dynamic type stored at that key.

## 4. Change Request: Preserving Insertion Order in `Library`
To make `ListAvailableBooks()` return available books in the order they were added without losing $O(1)$ ID lookups, I would add an `order []string` slice field to the `Library` struct in `library/library.go`. In `NewLibrary()`, I would initialize `order: make([]string, 0)`, and in `AddBook(b Book)`, after inserting `l.books[b.ID] = b`, I would append `b.ID` to `l.order`. Then in `ListAvailableBooks()`, instead of iterating over `for _, book := range l.books` (which has randomized map iteration order), I would iterate over `for _, id := range l.order`, look up `book := l.books[id]`, and append it to `available` if `!book.IsBorrowed`. Because `l.order` records IDs in insertion sequence, the returned slice will always match the order books were added.

## 5. Checkpoint
Self-check completed on 2026-12-12 before the Week 2 practice session (to be updated after peer review in Week 2 practice):
- `go run .` starts the top-level menu, `go vet ./...` reports no issues, and `go test ./...` passes across all four packages.
- Library rejects duplicate book IDs and missing book borrows; Shapes prints `Triangle  area: 6.00 perimeter: 12.00` for a 3-4-5 triangle; Bank refuses a `0` deposit and overdraft withdrawal without adding them to `Transactions`.

## Checkpoint – week 2 practice, 17.12.2026

Nodir Mukhammedov, SE-2536. Reviewer: Nuraziz.

### Summary

- Ping-pong: answered 3 card(s) (✓ 3, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 1:24, 0 hint(s) – Deposit loses its star.
- Change race: Employees in order – 3/3 tests in 1:35.
- Recall: 3 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListEployees returns all employees by their ID
- The least clear name, and why: nothing to ask

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                    | Req. | Topic | Result | My prediction | Did what A1 asks |
| ----------------------- | ---- | ----- | ------ | ------------- | ---------------- |
| Forget make             | L2   | Maps  | ✓      | –             | yes              |
| Why a map, why a slice? | L2   | Maps  | ✓      | –             | yes              |
| Same list twice?        | L6   | Maps  | ✓      | B1,B2,B3,B4   | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                                                                                          | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------ | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | name: Transactions  type: []Transaction                                                                            | ✓      |
| The exact error message when you borrow a book that does not exist.            | Book "its name" not found                                                                                          | ~      |
| Which of your BankAccount methods have a pointer receiver?                     | all 3                                                                                                              | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | inside PrintShape() the loop calls shapeNames() which uses switch between these 3 names(Circle, Rectangle, Square) | ~      |
| Key type and value type of the map in Company.                                 | Field: employees map[uint64]Employee: key type is uint64 Value Type: Employee interface                            | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint
 
- Everything was fine