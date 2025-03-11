package models

import (
	"errors"
)

var ErrOutOfBounds = errors.New("indexes are out of board")

type Board struct {
	grid [][]Symbol
}

func NewBoard(size int) Board {
	grid := make([][]Symbol, size)
	for i := range size {
		grid[i] = make([]Symbol, size)
	}

	return Board{
		grid: grid,
	}
}

func (b *Board) SetSymbol(row, column int, s Symbol) error {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return err
	}

	b.grid[row][column] = s

	return nil
}

func (b *Board) RemoveSymbol(row, column int) error {
	err := b.validateGridBounds(row, column)
	if err != nil {
		return err
	}

	b.grid[row][column] = SymbolUnset

	return nil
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
