package main

import (
	"math/rand"
	"time"
)

type Difficulty int

const (
	UnknownDifficulty Difficulty = iota
	Easy
	Medium
	Hard
)

func ParseDifficulty(s string) Difficulty {
	switch s {
	case "easy":
		return Easy
	case "medium":
		return Medium
	case "hard", "difficult":
		return Hard
	default:
		return UnknownDifficulty
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

// GenerateSolvedBoard creates a full valid 9x9 Sudoku solution via backtracking.
func GenerateSolvedBoard() [9][9]int {
	var grid [9][9]int
	fillDiagonalBoxes(&grid)
	backtrackFill(&grid, 0, 0)
	return grid
}

func fillDiagonalBoxes(grid *[9][9]int) {
	for k := 0; k < 9; k += 3 {
		perm := rand.Perm(9)
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				grid[k+i][k+j] = (perm[i*3+j] + 1)
			}
		}
	}
}

func backtrackFill(grid *[9][9]int, r, c int) bool {
	if r == 9 {
		return true
	}
	nr, nc := nextCell(r, c)
	if grid[r][c] != 0 {
		return backtrackFill(grid, nr, nc)
	}
	vals := rand.Perm(9)
	for _, v := range vals {
		v++
		if isSafe(*grid, r, c, v) {
			grid[r][c] = v
			if backtrackFill(grid, nr, nc) {
				return true
			}
			grid[r][c] = 0
		}
	}
	return false
}

func nextCell(r, c int) (int, int) {
	c++
	if c == 9 {
		c = 0
		r++
	}
	return r, c
}

func isSafe(grid [9][9]int, r, c, v int) bool {
	for i := 0; i < 9; i++ {
		if grid[r][i] == v || grid[i][c] == v {
			return false
		}
	}
	rb := (r / 3) * 3
	cb := (c / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if grid[rb+i][cb+j] == v {
				return false
			}
		}
	}
	return true
}

// IsMoveValid checks if placing v at (r,c) conflicts with current grid.
func IsMoveValid(grid [9][9]int, r, c, v int) bool {
	if v == 0 {
		return true
	}
	for i := 0; i < 9; i++ {
		if grid[r][i] == v {
			return false
		}
	}
	for i := 0; i < 9; i++ {
		if grid[i][c] == v {
			return false
		}
	}
	rb := (r / 3) * 3
	cb := (c / 3) * 3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if grid[rb+i][cb+j] == v {
				return false
			}
		}
	}
	return true
}

// CarvePuzzle removes numbers while maintaining a unique solution, targeting clue counts per difficulty.
func CarvePuzzle(solution [9][9]int, diff Difficulty) ([9][9]int, [9][9]bool, error) {
	var puzzle [9][9]int
	var fixed [9][9]bool
	// Start from solution
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			puzzle[r][c] = solution[r][c]
			fixed[r][c] = true
		}
	}

	// Target clues range
	minClues := 36 // easy default
	switch diff {
	case Easy:
		minClues = 38
	case Medium:
		minClues = 32
	case Hard:
		minClues = 28
	}

	cells := make([][2]int, 0, 81)
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			cells = append(cells, [2]int{r, c})
		}
	}
	// random order removal
	rand.Shuffle(len(cells), func(i, j int) { cells[i], cells[j] = cells[j], cells[i] })

	clues := 81
	for _, rc := range cells {
		if clues <= minClues {
			break
		}
		r, c := rc[0], rc[1]
		if puzzle[r][c] == 0 {
			continue
		}
		backup := puzzle[r][c]
		puzzle[r][c] = 0
		fixed[r][c] = false
		if countSolutions(puzzle, 2) != 1 { // no longer unique => revert
			puzzle[r][c] = backup
			fixed[r][c] = true
		} else {
			clues--
		}
	}

	// Ensure fixed reflects non-zero cells
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if puzzle[r][c] == 0 {
				fixed[r][c] = false
			}
		}
	}
	return puzzle, fixed, nil
}

// Solver utilities

func countSolutions(grid [9][9]int, cap int) int {
	cnt := 0
	solveCount(&grid, &cnt, cap)
	return cnt
}

func solveCount(grid *[9][9]int, cnt *int, cap int) bool {
	if *cnt >= cap { // stop early if we already exceeded cap
		return true
	}
	r, c, ok := findEmpty(*grid)
	if !ok {
		*cnt++
		return *cnt >= cap
	}
	// Try 1..9
	for v := 1; v <= 9; v++ {
		if isSafe(*grid, r, c, v) {
			grid[r][c] = v
			if solveCount(grid, cnt, cap) {
				return true
			}
			grid[r][c] = 0
		}
	}
	return false
}

func findEmpty(grid [9][9]int) (int, int, bool) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if grid[r][c] == 0 {
				return r, c, true
			}
		}
	}
	return 0, 0, false
}
