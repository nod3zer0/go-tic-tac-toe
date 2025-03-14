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
}

func (ps *PlayerService) NextPlayer() models.Player {
	if ps.playerIndex == len(ps.players) {
		ps.playerIndex = 0
	}

	p := ps.players[ps.playerIndex]
	ps.playerIndex++
	return p
}
