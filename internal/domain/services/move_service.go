package dservices

import (
	"fmt"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models/moves"
)

type RollbackMoveError struct {
	Requested int
	Maximum   int
}

func (rme *RollbackMoveError) Error() string {
	return fmt.Sprintf(
		"requested moves to rollback is greater than actual move count: requested %d, moves count %d",
		rme.Requested,
		rme.Maximum,
	)
}

type MoveService struct {
	moves []moves.Move
}

func NewMoveService() MoveService {
	return MoveService{}
}

func (ms *MoveService) Basic(row, column int, board models.Board, player models.Player) error {
	c := models.NewCoordinates(row, column)
	m := moves.NewBasicMove(c, player)

	err := m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply basic move: %w", err)
	}

	ms.moves = append(ms.moves, m)
	return nil
}

func (ms *MoveService) Swap(n int, board models.Board) error {
	m, err := moves.NewSwapMove(n, board)
	if err != nil {
		return fmt.Errorf("could not initialize swap move: %w", err)
	}

	err = m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply swap move: %w", err)
	}

	ms.moves = append(ms.moves, m)
	return nil
}

// Place places n random symbols on board. Returns error if there is not enough empty places.
func (ms *MoveService) Place(n int, board models.Board, players []models.Player) error {
	m, err := moves.NewPlaceMove(n, board, players)
	if err != nil {
		return fmt.Errorf("could not initialize place move: %w", err)
	}

	err = m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply place move: %w", err)
	}

	ms.moves = append(ms.moves, m)
	return nil
}

func (ms *MoveService) Remove(n int, board models.Board) error {
	m, err := moves.NewRemoveMove(n, board)
	if err != nil {
		return fmt.Errorf("could not initialize place move: %w", err)
	}
	err = m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply place move: %w", err)
	}
	ms.moves = append(ms.moves, m)
	return nil
}

func (ms *MoveService) Rollback(n int, board models.Board) error {
	if n > len(ms.moves) {
		return &RollbackMoveError{
			Requested: n,
			Maximum:   len(ms.moves),
		}
	}

	moveIndex := len(ms.moves) - n
	rollbackableMoves := ms.moves[moveIndex:]
	m := moves.NewRollbackMove(rollbackableMoves)

	err := m.Apply(board)
	if err != nil {
		return fmt.Errorf("could not apply rollback move: %w", err)
	}

	ms.moves = ms.moves[:moveIndex]
	return nil
}
