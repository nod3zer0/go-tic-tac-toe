package models

type Coordinates struct {
	Row    int
	Column int
}

func NewCoordinates(row, column int) Coordinates {
	return Coordinates{
		Row:    row,
		Column: column,
	}
}
