package models

type Player struct {
	Symbol Symbol
}

func NewPlayer(symbol Symbol) Player {
	return Player{
		Symbol: symbol,
	}
}
