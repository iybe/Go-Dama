package match

import "errors"

var (
	ErrMouseNotPressed  = errors.New("mouse not pressed")
	ErrPieceOtherPlayer = errors.New("piece other player")
	ErrInternalStateIncorrect = errors.New("state incorrect")
	ErrPositionSelectToMoveIsInvalid = errors.New("position select to move is invalid")
)
