package moves

type MoveSymbol string

const (
	BasicMoveSymbol    MoveSymbol = "B"
	RollbackMoveSymbol MoveSymbol = "R"
)

var MoveSymbols = []MoveSymbol{
	BasicMoveSymbol,
	RollbackMoveSymbol,
}
