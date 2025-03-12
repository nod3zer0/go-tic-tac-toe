package dservices

import "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"

type PlayerService struct {
	players     []models.Player
	playerIndex int
}

func NewPlayerService(playerCount int) PlayerService {
	return PlayerService{
		players: make([]models.Player, playerCount),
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
