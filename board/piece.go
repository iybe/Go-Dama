package board

import (
	"image/color"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

type Player uint8

const (
	PLAYER_ONE = iota
	PLAYER_TWO
)

type Piece struct {
	Id           int
	Board_x      int
	Board_y      int
	X            int
	Y            int
	Size         int
	Player       Player
	Special      bool
	Image        *ebiten.Image
	ImageOptions *ebiten.DrawImageOptions
}

func NewPiece(board_x, board_y, x, y, size int, p Player) *Piece {
	piece := Piece{}
	piece.Id = rand.Int()
	piece.Board_x = board_x
	piece.Board_y = board_y
	piece.X = x
	piece.Y = y
	piece.Size = size
	piece.Player = p

	imageP := ebiten.NewImage(size, size)
	if p == PLAYER_ONE {
		imageP.Fill(color.RGBA{R: 255, G: 0, B: 0, A: 255})
	} else {
		imageP.Fill(color.RGBA{R: 0, G: 0, B: 255, A: 255})
	}
	piece.Image = imageP

	posP := ebiten.GeoM{}
	posP.Translate((float64(x)), (float64(y)))
	imageOptionsP := ebiten.DrawImageOptions{}
	imageOptionsP.GeoM = posP
	piece.ImageOptions = &imageOptionsP

	return &piece
}

func (p *Piece) Draw(screen *ebiten.Image) {
	screen.DrawImage(p.Image, p.ImageOptions)
}

func (p *Piece) GetPositionsMove(board *Board) ([]*Position) {
	positionsMove := []*Position{}
	diagonalPositions := board.GetDiagonalPositions(p.Board_x, p.Board_y)

	// superior esquerdo = index in resp: 0
	// superior direito  = index in resp: 1
	// inferior esquerdo = index in resp: 2
	// inferior direito  = index in resp: 3

	var posAllowed []int
	if p.Player == PLAYER_ONE {
		posAllowed = []int{2, 3}
	} else {
		posAllowed = []int{0, 1}
	}

	for i := 0; i < 4; i++ {
		dPosition := diagonalPositions[i]
		// se existe posição
		if dPosition != nil {
			pieceLocal, _ := board.GetPieceByPosition(dPosition)
			// se nao tem peça e vai pra frente sem comer
			if pieceLocal == nil && slices.Contains(posAllowed, i) {
				positionsMove = append(positionsMove, dPosition)
			// e a peça é de um jogador diferente
			} else if pieceLocal.Player != p.Player {
				diagonalPositions2 := board.GetDiagonalPositions(dPosition.Board_x, dPosition.Board_y)
				// se na mesma diagonal depois da peça, tem posição
				if diagonalPositions2[i] != nil {
					pieceLocal2, _ := board.GetPieceByPosition(diagonalPositions2[i])
					// mas nao tem peça, pode ir
					if pieceLocal2 == nil {
						positionsMove = append(positionsMove, diagonalPositions2[i])
					}
				}
			}
		}
	}

	// TODO se tem posicao com peça adversaria, remover as posicoes sem peças

	return positionsMove
}