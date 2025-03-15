package dservices_test

import (
	"fmt"
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	dservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/services"
)

func TestNextPlayer(t *testing.T) {
	t.Parallel()
	playerCount := 100
	ps := dservices.NewPlayerService(playerCount)

	symbols := []models.Symbol{
		"X", "O", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N",
		"P", "Q", "R", "S", "T", "U", "V", "W", "Y", "Z",
	}

	for i := range make([]struct{}, playerCount) {
		player := ps.NextPlayer()
		expectedSymbol := symbols[i%len(symbols)]
		if i >= len(symbols) {
			expectedSymbol = models.Symbol(fmt.Sprintf("%s%d", expectedSymbol, i/len(symbols)))
		}
		if player.Symbol != expectedSymbol {
			t.Errorf("expected player %d to have symbol %s, got %s", i, expectedSymbol, player.Symbol)
		}
	}
}
