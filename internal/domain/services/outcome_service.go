package dservices

import "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"

type OutcomeService struct {
	winningSequence int
}

func NewOutcomeService(winningSequence int) OutcomeService {
	return OutcomeService{
		winningSequence: winningSequence,
	}
}

func (os *OutcomeService) Winner(b models.Board) *models.Symbol {
	_ = b
	return nil
}
