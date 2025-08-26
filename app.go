package main

import (
	"context"
	"errors"
	"fmt"
)

// GameState is sent to the frontend to render a board.

type GameState struct {
	Grid  [9][9]int  `json:"grid"`
	Fixed [9][9]bool `json:"fixed"`
	Level string     `json:"level"`
}

// App struct
type App struct {
	ctx      context.Context
	puzzle   [9][9]int
	solution [9][9]int
	fixed    [9][9]bool
	level    string
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// // Greet returns a greeting for the given name
// func (a *App) Greet(name string) string {
// 	return fmt.Sprintf("Hello %s, It's show time!", name)
// }

// NewGame creates a new puzzle for a given difficulty: "easy" | "medium" | "hard".
func (a *App) NewGame(level string) (GameState, error) {
	fmt.Println(" its active")
	if level == "" {
		level = "easy"
	}
	diff := ParseDifficulty(level)
	if diff == UnknownDifficulty {
		return GameState{}, fmt.Errorf("unknown difficulty: %s", level)
	}

	solved := GenerateSolvedBoard()
	puzzle, fixed, err := CarvePuzzle(solved, diff)
	if err != nil {
		return GameState{}, err
	}

	a.puzzle = puzzle
	a.solution = solved
	a.fixed = fixed
	a.level = level
	fmt.Println("GameState", GameState{Grid: a.puzzle, Fixed: a.fixed, Level: a.level})
	return GameState{Grid: a.puzzle, Fixed: a.fixed, Level: a.level}, nil
}

// GetState returns the current puzzle state.
func (a *App) GetState() GameState {
	return GameState{Grid: a.puzzle, Fixed: a.fixed, Level: a.level}
}

// SetCell sets a value (1..9 or 0 to clear) at row,col if not a fixed clue.
func (a *App) SetCell(row, col, val int) (GameState, error) {
	if row < 0 || row > 8 || col < 0 || col > 8 {
		return GameState{}, errors.New("row/col out of bounds")
	}
	if a.fixed[row][col] {
		return GameState{}, errors.New("cannot change a fixed clue")
	}
	if val < 0 || val > 9 {
		return GameState{}, errors.New("value must be 0..9")
	}
	// Validate immediate conflicts to keep board consistent
	if val != 0 && !IsMoveValid(a.puzzle, row, col, val) {
		return GameState{}, fmt.Errorf("invalid move: %d at (%d,%d)", val, row+1, col+1)
	}

	a.puzzle[row][col] = val
	return a.GetState(), nil
}

// CheckSolved verifies whether the current grid equals the solution.
func (a *App) CheckSolved() bool {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if a.puzzle[r][c] != a.solution[r][c] {
				return false
			}
		}
	}
	return true
}

// RevealSolution replaces the puzzle with the solved grid.
func (a *App) RevealSolution() GameState {
	a.puzzle = a.solution
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			a.fixed[r][c] = true
		}
	}
	return a.GetState()
}
