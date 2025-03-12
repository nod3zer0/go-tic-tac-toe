package aservices

import (
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	dservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/services"
)

type TicTacToe struct {
	Board models.Board

	PlayerService  dservices.PlayerService
	MoveService    dservices.MoveService
	OutcomeService dservices.OutcomeService
}

func NewTicTacToe(playerCount, boardSize, winningSequence int) TicTacToe {
	return TicTacToe{
		Board: models.NewBoard(boardSize),

		PlayerService:  dservices.NewPlayerService(playerCount),
		MoveService:    dservices.NewMoveService(),
		OutcomeService: dservices.NewOutcomeService(winningSequence),
	}
}

func (ttt *TicTacToe) Play() {
	panic("not implemented")
}
