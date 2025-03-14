package models_test

import (
	"testing"

	"gitlab.fi.muni.cz/pv260/RedHat/team-5/tictactoe/internal/domain/models"
)

func TestBoardStringer(t *testing.T) {
	t.Parallel()

	t.Run("Single symbol", func(t *testing.T) {
		t.Parallel()

		expected := `+-+-+-+
| | | |
+-+-+-+
| |@| |
+-+-+-+
| | | |
+-+-+-+
`

		b := models.NewBoard(3)
		err := b.SetSymbol(1, 1, "@")
		if err != nil {
			t.Fatalf("could not set symbol on board: %v", err)
		}

		actual := b.String()

		if expected != actual {
			t.Errorf("board representation does not match - expected: %s, actual: %s", expected, actual)
		}
	})

	t.Run("Multiple symbols with multiple symbol sizes", func(t *testing.T) {
		t.Parallel()

		expected := `+-----+-----+-----+-----+-----+
|     |     |     |     |    #|
+-----+-----+-----+-----+-----+
|     |     |     |     |     |
+-----+-----+-----+-----+-----+
|%%%%%|     |     |     |     |
+-----+-----+-----+-----+-----+
|     |     |  @@@|     |     |
+-----+-----+-----+-----+-----+
|     |     |     |     |     |
+-----+-----+-----+-----+-----+
`

		b := models.NewBoard(5)
		err := b.SetSymbol(3, 2, "@@@")
		if err != nil {
			t.Fatalf("could not set symbol on board: %v", err)
		}

		err = b.SetSymbol(0, 4, "#")
		if err != nil {
			t.Fatalf("could not set symbol on board: %v", err)
		}

		err = b.SetSymbol(2, 0, "%%%%%")
		if err != nil {
			t.Fatalf("could not set symbol on board: %v", err)
		}

		actual := b.String()

		if expected != actual {
			t.Errorf("board representation does not match - expected: %s, actual: %s", expected, actual)
		}
	})
}
