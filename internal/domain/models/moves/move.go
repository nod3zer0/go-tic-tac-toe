package moves

import "github.com/nod3zer0/go-tic-tac-toe/internal/domain/models"

type Move interface {
	Apply(board models.Board) error
	Revert(board models.Board) error
}
