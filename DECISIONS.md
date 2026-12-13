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
- Pending Week 2 practice: swap laptops with a classmate for peer review and record their feedback and any follow-up commit here.
