package board

import "errors"

var (
	ErrPositionNotFound = errors.New("position not found")
	ErrPieceNotFound = errors.New("piece not found")
)
