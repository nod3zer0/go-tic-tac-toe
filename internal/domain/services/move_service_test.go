package dservices_test

import (
	"errors"
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	dservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/services"
)

func testData() (ms dservices.MoveService, player models.Player, size int) {
	ms = dservices.NewMoveService()
	player = models.NewPlayer("#")
	size = 3

	return
}

func TestMoveService_Basic(t *testing.T) {
	t.Parallel()

	t.Run("Add symbol to valid location", func(t *testing.T) {
		t.Parallel()
		ms, player, size := testData()

		board := models.NewBoard(size)
		var row int
		var column int

		err := ms.Basic(row, column, board, player)
		if err != nil {
			t.Errorf("Should not return error, but got '%v'", err)
		}

		symbol, _ := board.GetSymbol(row, column)

		if symbol != player.Symbol {
			t.Errorf("Symbol not added correctly, '%s' != '%s'", symbol, player.Symbol)
		}
	})

	t.Run("Add symbol to invalid location", func(t *testing.T) {
		t.Parallel()
		ms, player, size := testData()

		board := models.NewBoard(size)
		row := size
		var column int

		err := ms.Basic(row, column, board, player)
		if !errors.Is(err, models.ErrOutOfBounds) {
			t.Errorf("Should return '%v', but got '%v'", models.ErrOutOfBounds, err)
		}
	})

	t.Run("Add symbol twice", func(t *testing.T) {
		t.Parallel()
		ms, player, size := testData()

		board := models.NewBoard(size)
		var row int
		var column int

		_ = ms.Basic(row, column, board, player)
		err := ms.Basic(row, column, board, player)
		if !errors.Is(err, models.ErrSymbolPlaced) {
			t.Errorf("Should return '%v', but got '%v'", models.ErrSymbolPlaced, err)
		}
	})
}
