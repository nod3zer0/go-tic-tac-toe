package moves

import "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"

type Move interface {
	Apply(board models.Board) error
	Revert(board models.Board) error
}
