# DECISIONS.md

## Self-Check Results

### 1. General Application

- [x] `go run .` starts successfully.
- [x] The top-level menu works correctly (menu options still need final runtime confirmation).
- [x] `go vet ./...` reports no issues.

**Result:** The application starts successfully, and `go vet ./...` reports no problems. The main menu is implemented with four options: Library, Shapes, Company, and Bank. Final navigation testing remains to be confirmed.

### 2. Library

- [x] Adding a book twice with the same ID returns an error.
- [x] Borrowing a book that does not exist returns an error.

**Result:** Both checks work as expected.

### 3. Shapes

- [x] A 3-4-5 triangle prints the correct area: 6.00.
- [x] A 3-4-5 triangle prints the correct perimeter: 12.00.

**Result:** Both calculations produce the expected results.

### 4. Bank

- [x] A deposit of 0 is refused.
- [x] A withdrawal above the available balance is refused.
- [x] Transaction history contains only successful operations.

**Result:** All three checks work as expected.

### 5. Code Naming and Comments

**Clearest name:** `ListAvailableBooks()`

This is a clear and descriptive function name because it explains exactly what the function does: it returns the books that are currently available in the library.

**Least clear name:** `v` in the `readAmount()` function in `bank.go`.

The name is too short and does not explain what value the variable stores. A more descriptive name, such as `amount`, would make the code easier to read and understand.
