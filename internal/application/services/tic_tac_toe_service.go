package aservices

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
	dservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/services"
)

type TicTacToe struct {
	Board models.Board

	PlayerService  dservices.PlayerService
	MoveService    dservices.MoveService
	OutcomeService dservices.OutcomeService
}

func NewTicTacToe(playerCount int, boardSize, winningSequence int) TicTacToe {
	return TicTacToe{
		Board: models.NewBoard(boardSize),

		PlayerService:  dservices.NewPlayerService(playerCount),
		MoveService:    dservices.NewMoveService(),
		OutcomeService: dservices.NewOutcomeService(winningSequence),
	}
}

func (ttt *TicTacToe) Play(input io.Reader, output io.Writer) {
	reader := bufio.NewReader(input)
	writer := bufio.NewWriter(output)

	ttt.showInitialBoard(writer)

	player := ttt.PlayerService.NextPlayer()

	// main game loop
	for {
		ttt.showCurrentPlayer(writer, player)

		row, col, err := ttt.getPlayerMove(reader, writer)
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Fprintln(writer, "Game ended due to EOF.")
				writer.Flush()
				return
			}
			fmt.Fprintln(writer, "Invalid move:", err)
			writer.Flush()
			continue
		}

		err = ttt.MoveService.Basic(row, col, ttt.Board, player)
		if err != nil {
			fmt.Fprintln(writer, "Invalid move:", err)
			writer.Flush()
			continue
		}

		ttt.printBoard(writer)

		if ttt.checkGameEnd(writer, player) {
			return
		}
		player = ttt.PlayerService.NextPlayer()
	}
}

func (ttt *TicTacToe) showCurrentPlayer(writer *bufio.Writer, player models.Player) {
	fmt.Fprintf(writer, "Player %s's turn\n", player.Symbol)
	writer.Flush()
}

func (ttt *TicTacToe) showInitialBoard(writer *bufio.Writer) {
	fmt.Fprintln(writer, ttt.Board.String())
	writer.Flush()
}

func (ttt *TicTacToe) getPlayerMove(reader *bufio.Reader, writer *bufio.Writer) (int, int, error) {
	var row, col int

	fmt.Fprint(writer, "Enter your move (row and column): ")
	writer.Flush()
	parsed, err := fmt.Fscanf(reader, "%d %d\n", &row, &col)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return -1, -1, io.EOF
		}
		if parsed == 0 { // Flush the input buffer if none were parsed
			_, _ = reader.ReadString('\n')
		}
		return -1, -1, fmt.Errorf("failed to scan input: %w", err)
	}
	return row, col, nil
}

func (ttt *TicTacToe) printBoard(writer *bufio.Writer) {
	fmt.Fprintln(writer, ttt.Board.String())
	writer.Flush()
}

func (ttt *TicTacToe) checkGameEnd(writer *bufio.Writer, player models.Player) bool {
	winner := ttt.OutcomeService.Winner(ttt.Board)
	if winner != "" {
		fmt.Fprintf(writer, "Player %s wins!\n", player.Symbol)
		writer.Flush()
		return true
	}

	return false
}
