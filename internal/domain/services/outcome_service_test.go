package dservices_test

import (
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	dservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/services"
)

func createBoard(t *testing.T, symbol models.Symbol, coordinates [][2]int) models.Board {
	t.Helper()

	size := 3
	player := models.NewPlayer(symbol)
	board := models.NewBoard(size)

	for _, xy := range coordinates {
		err := board.SetSymbol(xy[1], xy[0], player.Symbol)
		if err != nil {
			t.Fatal(err)
		}
	}

	return board
}

func TestOutcomeService_Winner(t *testing.T) {
	t.Parallel()

	winningSequence := 3
	var symbol models.Symbol = "#"

	tests := []struct {
		name        string
		coordinates [][2]int
		want        models.Symbol
	}{
		{"empty board", [][2]int{}, models.SymbolUnset},
		{"2 horizontal", [][2]int{{0, 0}, {1, 0}}, models.SymbolUnset},
		{"2 vertical", [][2]int{{0, 0}, {0, 1}}, models.SymbolUnset},
		{"2 backslash", [][2]int{{0, 0}, {1, 1}}, models.SymbolUnset},
		{"2 slash", [][2]int{{0, 1}, {1, 0}}, models.SymbolUnset},
		{"3 horizontal top", [][2]int{{0, 0}, {1, 0}, {2, 0}}, symbol},
		{"3 horizontal down", [][2]int{{0, 2}, {1, 2}, {2, 2}}, symbol},
		{"3 vertical left", [][2]int{{0, 0}, {0, 1}, {0, 2}}, symbol},
		{"3 vertical right", [][2]int{{2, 0}, {2, 1}, {2, 2}}, symbol},
		{"3 backslash", [][2]int{{0, 0}, {1, 1}, {2, 2}}, symbol},
		{"3 slash", [][2]int{{0, 2}, {1, 1}, {2, 0}}, symbol},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			os := dservices.NewOutcomeService(winningSequence)
			winner := os.Winner(createBoard(t, symbol, tt.coordinates))

			if winner != tt.want {
				t.Errorf("Winner() = '%s', want '%s'", winner, tt.want)
			}
		})
	}
}
