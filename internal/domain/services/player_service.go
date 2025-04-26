package dservices

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

var symbols = []models.Symbol{
	"X", "O", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N",
	"P", "Q", "R", "S", "T", "U", "V", "W", "Y", "Z",
}

type PlayerService struct {
	players     []models.Player
	playerIndex int
}

func NewPlayerService(playerCount int) PlayerService {
	ps := PlayerService{
		players: make([]models.Player, playerCount),
	}
	ps.InitializePlayers(playerCount)
	return ps
}

func (ps *PlayerService) InitializePlayers(playerCount int) {
	for i := range make([]struct{}, playerCount) {
		symbol := symbols[i%len(symbols)]
		if i >= len(symbols) {
			symbol = models.Symbol(fmt.Sprintf("%s%d", symbol, i/len(symbols)))
		}
		ps.players[i] = models.Player{
			Symbol: symbol,
		}
	}

	// -1 so that it is 0 after increment in NextPlayer
	ps.playerIndex = -1
}

func (ps *PlayerService) CurrentPlayer() models.Player {
	return ps.players[ps.playerIndex]
}

func (ps *PlayerService) NextPlayer() models.Player {
	ps.playerIndex++

	// Out of bounds, get back to 0.
	if ps.playerIndex == len(ps.players) {
		ps.playerIndex = 0
	}

	return ps.CurrentPlayer()
}

func (ps *PlayerService) AllPlayers() []models.Player {
	return ps.players
}
