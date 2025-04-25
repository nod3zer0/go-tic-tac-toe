package models

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrOutOfBounds  = errors.New("indexes are out of board")
	ErrSymbolPlaced = errors.New("symbol is placed already")
)

// Board to play the game on, represented as two-dimensional grid of symbols.
type Board struct {
	grid [][]Symbol
}

// NewBoard creates board of size * size empty squares.
func NewBoard(size int) Board {
	grid := make([][]Symbol, size)
	for i := range size {
		grid[i] = make([]Symbol, size)

		// Initialize with unset symbol
		for j := range size {
			grid[i][j] = SymbolUnset
		}
	}

	return Board{
		grid: grid,
	}
}

// Size returns number of squares in rows and columns.
func (b *Board) Size() int {
	return len(b.grid)
}

// SetSymbol sets given symbol to given row and column on board.
// Returns error when coordinates are out of board bounds.
func (b *Board) SetSymbol(row, column int, s Symbol) error {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return err
	}

	b.grid[row][column] = s

	return nil
}

func (b *Board) SetSymbolCoords(coordinates Coordinates, s Symbol) error {
	return b.SetSymbol(coordinates.Row, coordinates.Column, s)
}

// IsTaken determines whether square with given row and column contains symbol.
// Returns error when coordinates are out of board bounds.
func (b *Board) IsTaken(row, column int) (bool, error) {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return false, err
	}

	return b.grid[row][column] != SymbolUnset, nil
}

func (b *Board) IsTakenCoords(coordinates Coordinates) (bool, error) {
	return b.IsTaken(coordinates.Row, coordinates.Column)
}

// GetSymbol retrieves symbol present at given row and column on the board.
// Returns error when coordinates are out of board bounds.
func (b *Board) GetSymbol(row, column int) (Symbol, error) {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return "", err
	}

	return b.grid[row][column], nil
}

func (b *Board) GetSymbolCoords(coordinates Coordinates) (Symbol, error) {
	return b.GetSymbol(coordinates.Row, coordinates.Column)
}

// RemoveSymbol makes square at given row and column unoccupied.
// Returns error when coordinates are out of board bounds.
func (b *Board) RemoveSymbol(row, column int) error {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return err
	}

	b.grid[row][column] = SymbolUnset

	return nil
}

func (b *Board) RemoveSymbolCoords(coordinates Coordinates) error {
	return b.RemoveSymbol(coordinates.Row, coordinates.Column)
}

func (b *Board) String() string {
	var largestSymbolSize int
	for _, row := range b.grid {
		for _, symbol := range row {
			largestSymbolSize = max(largestSymbolSize, len(symbol))
		}
	}

	var builder strings.Builder

	size := len(b.grid)
	boardSymbolOutline := "+" + strings.Repeat("-", largestSymbolSize)
	boardOutline := strings.Repeat(boardSymbolOutline, size) + "+\n"

	for _, row := range b.grid {
		builder.WriteString(boardOutline)
		for _, symbol := range row {
			builder.WriteString(fmt.Sprintf("|%*s", largestSymbolSize, symbol))
		}

		builder.WriteString("|\n")
	}

	builder.WriteString(boardOutline)

	return builder.String()
}

func (b *Board) validateGridBounds(row, column int) error {
	if row >= len(b.grid) || row < 0 {
		return ErrOutOfBounds
	}

	if column >= len(b.grid) || column < 0 {
		return ErrOutOfBounds
	}

	return nil
}
