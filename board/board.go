package board

import (
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

/*
PLAYER_1 -> cima
PLAYER_2 -> baixo
*/

const (
	SIZE_POSITION       = 80
	SIZE_PIECE          = 46
	NUMBER_POSITIONS    = 9
	MARGIN_TOP          = 0
	TYPE_POSITION_PIECE = POSITION_BLACK
)

type BoardPositions [NUMBER_POSITIONS][NUMBER_POSITIONS]*Position
type BoardPieces []*Piece

type Board struct {
	Positions BoardPositions
	Pieces    BoardPieces
}

func NewBoard() *Board {
	board := Board{}
	board.Positions = createPositions()
	board.Pieces = createPieces(board.Positions)
	return &board
}

func createPositions() BoardPositions {
	var positions BoardPositions
	types := []TypePosition{POSITION_BLACK, POSITION_WHITE}

	// a = x
	// b = y
	for a := 0; a < NUMBER_POSITIONS; a++ {
		y := (a * SIZE_POSITION) + MARGIN_TOP
		for b := 0; b < NUMBER_POSITIONS; b++ {
			x := b * SIZE_POSITION
			t := types[((a*NUMBER_POSITIONS)+b)%2]
			newPosition := NewPosition(a, b, x, y, SIZE_POSITION, t)
			positions[a][b] = newPosition
		}
	}

	return positions
}

func createPieces(positions BoardPositions) BoardPieces {
	var pieces BoardPieces
	// parte de cima
	// i = 0..2 , j = 0..NUMBER_POSITIONS-1
	for i := 0; i < 3; i++ {
		y := (i * SIZE_POSITION) + MARGIN_TOP
		y += (SIZE_POSITION - SIZE_PIECE) / 2
		for j := 0; j < NUMBER_POSITIONS; j++ {
			x := j * SIZE_POSITION
			x += (SIZE_POSITION - SIZE_PIECE) / 2
			if positions[i][j].Type == TYPE_POSITION_PIECE {
				pieces = append(pieces, NewPiece(i, j, x, y, SIZE_PIECE, PLAYER_ONE))
			}
		}
	}

	// parte de baixo
	// i = NUMBER_POSITIONS-3..NUMBER_POSITIONS-1
	// j = 0..NUMBER_POSITIONS-1
	for i := NUMBER_POSITIONS - 3; i < NUMBER_POSITIONS; i++ {
		y := (i * SIZE_POSITION) + MARGIN_TOP
		y += (SIZE_POSITION - SIZE_PIECE) / 2
		for j := 0; j < NUMBER_POSITIONS; j++ {
			x := j * SIZE_POSITION
			x += (SIZE_POSITION - SIZE_PIECE) / 2
			if positions[i][j].Type == TYPE_POSITION_PIECE {
				pieces = append(pieces, NewPiece(i, j, x, y, SIZE_PIECE, PLAYER_TWO))
			}
		}
	}

	return pieces
}

func (b *Board) Draw(screen *ebiten.Image) {
	for i := 0; i < NUMBER_POSITIONS; i++ {
		for j := 0; j < NUMBER_POSITIONS; j++ {
			b.Positions[i][j].Draw(screen)
		}
	}

	for _, p := range b.Pieces {
		p.Draw(screen)
	}
}

func (b *Board) GetDiagonalPositions(board_x, board_y int) []*Position {
	positions := []*Position{}

	rxs := []int{-1,-1,1,1}
	rys := []int{-1,1,-1,1}

	// superior esquerdo = -1, -1 - index in resp: 0
	// superior direito  = -1,  1 - index in resp: 1
	// inferior esquerdo =  1, -1 - index in resp: 2
	// inferior direito  =  1,  1 - index in resp: 3
	//   0 1 2
	// 0 o - o
	// 1 - x -
	// 2 o - o

	for i := 0; i < 4; i++ {
		rx := board_x + rxs[i]
		ry := board_y + rys[i]
		if !CoordinatesIsValidInBoard(rx, ry) {
			positions = append(positions, nil)
		} else {
			positions = append(positions, b.Positions[rx][ry])
		}	
	}

	return positions
}

func (b *Board) SelectPosition(x, y int) error {
	b.DeselectAll()
	position, err := b.GetPosition(x, y)
	if err != nil {
		return err
	}

	position.Selected = true
	return nil
}

func (b *Board) DeselectAll() {
	for i := 0; i < NUMBER_POSITIONS; i++ {
		for j := 0; j < NUMBER_POSITIONS; j++ {
			b.Positions[i][j].Selected = false
		}
	}
}

func (b *Board) GetPosition(x, y int) (*Position, error) {
	for i := 0; i < NUMBER_POSITIONS; i++ {
		for j := 0; j < NUMBER_POSITIONS; j++ {
			xb := b.Positions[i][j].X
			yb := b.Positions[i][j].Y
			sizeb := b.Positions[i][j].Size
			if (x >= xb && x <= (xb+sizeb)) && (y >= yb && y <= (yb+sizeb)) {
				return b.Positions[i][j], nil
			}
		}
	}
	return nil, ErrPositionNotFound
}

func (b *Board) GetPieceByPosition(position *Position) (*Piece, error) {
	for _, p := range b.Pieces {
		if p.Board_x == position.Board_x && p.Board_y == position.Board_y {
			return p, nil
		}
	}
	return nil, ErrPieceNotFound
}

func CoordinatesIsValidInBoard(x, y int) bool {
	if (x >= 0 && x < NUMBER_POSITIONS) && (y >= 0 && y < NUMBER_POSITIONS) {
		return true
	}
	return false
}

func (b *Board) HasPieceBetweenPositions(xb1, yb1, xb2, yb2 int) (bool, *Piece) {
	dfx := (int)(math.Abs(float64(xb1 - xb2)))
	dfy := (int)(math.Abs(float64(yb1 - yb2)))
	
	if dfx == 1 && dfy == 1 {
		return false, nil
	}

	// superior esquerdo = 0
	// superior direito  = 1
	// inferior esquerdo = 2
	// inferior direito  = 3
	//   0 1 2 3 4
	// 0 2 - - - 2
	// 1 - o - o -
	// 2 - - 1 - -
	// 3 - o - o -
	// 4 2 - - - 2

	// vamos achar a direcao de 2 em relacao a 1
	var direction int
	if xb2 < xb1 && yb2 < yb1 {
		direction = 0
	} else if xb2 > xb1 && yb2 < yb1 {
		direction = 1
	} else if xb2 < xb1 && yb2 > yb1 {
		direction = 2
	} else {
		direction = 3
	}

	rxs := []int{-1,-1,1,1}
	rys := []int{-1,1,-1,1}

	bxpiece := rxs[direction] + xb1
	bypiece := rys[direction] + yb1

	pieceEat, err := b.GetPieceByPosition(b.Positions[bxpiece][bypiece])
	if err != nil {
		return false, nil	
	}

	return true, pieceEat
}

func (b *Board) RemovePiece(pieceToRemove *Piece) {
	b.Pieces = slices.DeleteFunc(b.Pieces, func(p *Piece) bool {
		return p.Id == pieceToRemove.Id
	})
}