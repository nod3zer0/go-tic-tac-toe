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

	ttt.PlayerService.NextPlayer()

	// main game loop
	for {
		if !ttt.userInputLoop(reader, writer) {
			return
		}

		ttt.printBoard(writer)

		winner := ttt.OutcomeService.Winner(ttt.Board)
		if winner != models.SymbolUnset {
			ttt.printWinner(writer, winner)
			return
		}

		ttt.PlayerService.NextPlayer()
	}
}

// Keeps asking user for input until they provide valid move. Returns true if game should continue.
func (ttt *TicTacToe) userInputLoop(reader *bufio.Reader, writer *bufio.Writer) bool {
	for {
		ttt.showCurrentPlayer(writer, ttt.PlayerService.CurrentPlayer())

		input, err := ttt.getPlayerInput(reader, writer)
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Fprintln(writer, "Game ended due to EOF.")
				writer.Flush()
				return false
			}
			fmt.Fprintln(writer, "Failed to read input:", err)
			writer.Flush()
			continue
		}

		err = ttt.interpretInput(input)
		if err != nil {
			fmt.Fprintln(writer, "Invalid move:", err)
			writer.Flush()
			continue
		}

		return true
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

func (ttt *TicTacToe) getPlayerInput(reader *bufio.Reader, writer *bufio.Writer) (string, error) {
	fmt.Fprint(writer, "Enter your move: ")
	writer.Flush()

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to scan input: %w", err)
	}

	return input, nil
}

var ErrMoveNotRecognized = errors.New("move is not recognized")

// Tries to parse user input and run the appropriate function. Returns true on success.
func (ttt *TicTacToe) interpretInput(input string) error {
	var row, col, n int
	var moveError error

	// other moves shall be added when implemented
	if _, err := fmt.Sscanf(input, "%d %d", &row, &col); err == nil {
		moveError = ttt.MoveService.Basic(row, col, ttt.Board, ttt.PlayerService.CurrentPlayer())
	} else if _, err := fmt.Sscanf(input, "P %d", &n); err == nil {
		moveError = ttt.MoveService.Place(n, ttt.Board, ttt.PlayerService.AllPlayers())
	} else if _, err := fmt.Sscanf(input, "D %d", &n); err == nil {
		moveError = ttt.MoveService.Remove(n, ttt.Board)
	} else if _, err := fmt.Sscanf(input, "R %d", &n); err == nil {
		moveError = ttt.MoveService.Rollback(n, ttt.Board)
	} else if _, err := fmt.Sscanf(input, "S %d", &n); err == nil {
		moveError = ttt.MoveService.Swap(n, ttt.Board)
	} else {
		moveError = ErrMoveNotRecognized
	}

	return moveError
}

func (ttt *TicTacToe) printBoard(writer *bufio.Writer) {
	fmt.Fprintln(writer, ttt.Board.String())
	writer.Flush()
}

func (ttt *TicTacToe) printWinner(writer *bufio.Writer, winner models.Symbol) {
	fmt.Fprintf(writer, "Player %s wins!\n", winner)
	writer.Flush()
}
