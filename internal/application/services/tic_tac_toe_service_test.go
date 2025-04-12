package aservices_test

import (
	"bytes"
	"strings"
	"testing"

	aservices "gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/application/services"
)

const (
	winMessage = "Player X wins!\n"
)

func TestTicTacToeService_Play_PlayerWins_Horizontal(t *testing.T) {
	t.Parallel()
	input := "0 0\n1 0\n0 1\n1 1\n0 2\n"
	expectedOutput := winMessage

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToeService_Play_PlayerWins_Vertical(t *testing.T) {
	t.Parallel()
	input := "0 0\n0 1\n1 0\n1 1\n2 0\n"
	expectedOutput := winMessage

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToeService_Play_PlayerWinsWithDiagonal(t *testing.T) {
	t.Parallel()
	input := "0 0\n1 0\n1 1\n0 1\n2 2\n"
	expectedOutput := winMessage

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToeService_EOF(t *testing.T) {
	t.Parallel()
	input := "0 0\n1 0\n0 1\n1 1\n0\n"
	expectedOutput := "Game ended due to EOF.\n"

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToeService_InvalidInput(t *testing.T) {
	t.Parallel()
	input := "asdasdasda\n"
	expectedOutput := "Invalid move"

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToeService_InvalidInput_2(t *testing.T) {
	t.Parallel()
	input := "1\n1 1\n"
	expectedOutput := "Invalid move:"

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}

func TestTicTacToe_InvalidMove(t *testing.T) {
	t.Parallel()
	input := "0 0\n0 0\n0 1\n0 1\n"
	expectedOutput := "Invalid move"

	mockInput := strings.NewReader(input)
	mockOutput := new(bytes.Buffer)

	ttt := aservices.NewTicTacToe(2, 3, 3)

	ttt.Play(mockInput, mockOutput)

	if !strings.Contains(mockOutput.String(), expectedOutput) {
		t.Errorf("expected output to contain %q, got %q", expectedOutput, mockOutput.String())
	}
}
