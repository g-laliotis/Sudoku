#  Sudoku Solver in Go

A simple **Sudoku solver** written in Go.  
It validates a given Sudoku grid and solves it using a **backtracking algorithm**.

A valid Sudoku must have **only one unique solution**.  
If the input grid has no solution or multiple solutions, the program will report it.

---

##  Usage

Run the program with Go:

```bash
go run main/main.go <9 sudoku rows>
```

- Each row must contain exactly **9 characters**.
- Digits `1–9` represent fixed numbers.
- A dot `.` represents an empty cell.

---

##  Examples

###  Example 1 – Valid Sudoku

```bash
go run main/main.go ".96.4...1" "1...6...4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
```

**Output:**
```
Sudoku has the following unique solution:
[3 9 6 2 4 5 7 8 1]
[1 7 8 3 6 9 5 2 4]
[5 2 4 8 1 7 3 9 6]
[2 8 7 9 5 1 6 4 3]
[9 3 1 4 8 6 2 7 5]
[4 6 5 7 2 3 9 1 8]
[7 1 2 6 3 8 4 5 9]
[6 5 9 1 7 4 8 3 2]
[8 4 3 5 9 2 1 6 7]
```

---

###  Example 2 – Invalid Input

```bash
go run main/main.go 1 2 3 4
```

**Output:**
```
The number of input arguments is not valid.
```

---

###  Example 3 – Invalid Sudoku (conflict in input)

```bash
go run main/main.go ".96.4...1" "1...6.1.4" "5.481.39." "..795..43" ".3..8...." "4.5.23.18" ".1.63..59" ".59.7.83." "..359...7"
```

**Output:**
```
Your starting sudoku numbers are not valid.
```

---

##  Built-in Examples

You can also run the solver with **predefined examples**:

```bash
go run main/main.go --examples
```

This will test:
- A valid Sudoku with unique solution  
- An empty grid (multiple solutions → invalid)  
- Invalid grids (row/column conflicts)  
- A nearly complete Sudoku (one solution)  

---

##  Project Structure

```
.
├── go.mod       # Go module definition
├── main.go      # CLI handling, argument parsing, input validation
├── sudoku.go    # Core Sudoku solver and validation logic
```

---

##  How It Works

- Uses recursive **backtracking** to solve the Sudoku.
- Validates input before solving:
  - Must be **9 rows × 9 columns**
  - Only `1–9` and `.` allowed
  - No duplicate conflicts in rows, columns, or subgrids
- Guarantees uniqueness:
  - Stops early if more than one solution is found.
- Reports:
  - `Error` → invalid input or invalid Sudoku
  - Solution grid → exactly one valid solution
  - `no solution` → unsolvable grid
  - `multiple solutions` → more than one valid solution

---

##  Requirements

- [Go 1.18+](https://go.dev/dl/) (or newer)

---

##  Author

Giorgos Laliotis
