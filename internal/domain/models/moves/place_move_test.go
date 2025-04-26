package moves_test

import (
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models/moves"
)

func testPlayers() []models.Player {
	return []models.Player{models.NewPlayer("X"), models.NewPlayer("O")}
}

func TestNewPlaceMove(t *testing.T) {
	t.Parallel()

	t.Run("Create PlaceMove with valid n", func(t *testing.T) {
		t.Parallel()

		board := models.NewBoard(3)

		placeMove, err := moves.NewPlaceMove(2, board, testPlayers())
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if len(placeMove.Placements()) != 2 {
			t.Errorf("expected 2 placements, got %d", len(placeMove.Placements()))
		}
	})

	t.Run("Fail when n exceeds available coordinates", func(t *testing.T) {
		t.Parallel()

		board := models.NewBoard(1)

		_, err := moves.NewPlaceMove(2, board, testPlayers())
		if err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
}

func TestPlaceMove_Apply(t *testing.T) {
	t.Parallel()

	board := models.NewBoard(3)

	placeMove, err := moves.NewPlaceMove(2, board, testPlayers())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	err = placeMove.Apply(board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for coordinates := range placeMove.Placements() {
		symbol, _ := board.GetSymbol(coordinates.Row, coordinates.Column)
		if symbol == models.SymbolUnset {
			t.Errorf("expected symbol to be set")
		}
	}
}

func TestPlaceMove_Revert(t *testing.T) {
	t.Parallel()

	board := models.NewBoard(3)

	placeMove, err := moves.NewPlaceMove(2, board, testPlayers())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_ = placeMove.Apply(board)
	err = placeMove.Revert(board)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	for coordinates := range placeMove.Placements() {
		symbol, _ := board.GetSymbol(coordinates.Row, coordinates.Column)
		if symbol != models.SymbolUnset {
			t.Errorf("expected symbol to be unset, got %s", symbol)
		}
	}
}
