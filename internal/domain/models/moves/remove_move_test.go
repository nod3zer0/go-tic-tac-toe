package moves_test

import (
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models/moves"
)

func TestNewRemoveMove(t *testing.T) {
	t.Parallel()

	t.Run("Create RemoveMove with valid n", func(t *testing.T) {
		t.Parallel()

		board := models.NewBoard(3)
		_ = board.SetSymbol(0, 0, "X")
		_ = board.SetSymbol(1, 1, "O")
		_ = board.SetSymbol(2, 2, "X")

		removeMove, err := moves.NewRemoveMove(2, board)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(removeMove.Placements()) != 2 {
			t.Errorf("expected 2 placements, got %d", len(removeMove.Placements()))
		}
	})

	t.Run("Fail when n exceeds available coordinates", func(t *testing.T) {
		t.Parallel()

		board := models.NewBoard(3)
		_ = board.SetSymbol(0, 0, "X")

		_, err := moves.NewRemoveMove(2, board)
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
}

func TestRemoveMove_Apply(t *testing.T) {
	t.Parallel()

	board := models.NewBoard(3)
	_ = board.SetSymbol(0, 0, "X")
	_ = board.SetSymbol(1, 1, "O")
	_ = board.SetSymbol(2, 2, "X")

	removeMove, err := moves.NewRemoveMove(2, board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	err = removeMove.Apply(board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for coordinates := range removeMove.Placements() {
		symbol, _ := board.GetSymbol(coordinates.Row, coordinates.Column)
		if symbol != models.SymbolUnset {
			t.Errorf("expected symbol to be unset, got %s", symbol)
		}
	}
}

func TestRemoveMove_Revert(t *testing.T) {
	t.Parallel()

	board := models.NewBoard(3)
	_ = board.SetSymbol(0, 0, "X")
	_ = board.SetSymbol(1, 1, "O")
	_ = board.SetSymbol(2, 2, "X")

	removeMove, err := moves.NewRemoveMove(2, board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_ = removeMove.Apply(board)
	err = removeMove.Revert(board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for coordinates, player := range removeMove.Placements() {
		symbol, _ := board.GetSymbol(coordinates.Row, coordinates.Column)
		if symbol != player.Symbol {
			t.Errorf("expected symbol to be %s, got %s", player.Symbol, symbol)
		}
	}
}
