package board

import (
	"image/color"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

type TypePosition uint8
const (
	POSITION_BLACK = iota
	POSITION_WHITE
)

type Position struct {
	Id           int
	Board_x      int
	Board_y      int
	X            int
	Y            int
	Size         int
	Type         TypePosition
	Image        *ebiten.Image
	ImageOptions *ebiten.DrawImageOptions
	Selected     bool
}

func NewPosition(board_x, board_y, x, y, size int, t TypePosition) *Position {
	position := Position{}
	position.Id = rand.Int()
	position.Board_x = board_x
	position.Board_y = board_y
	position.X = x
	position.Y = y
	position.Size = size
	position.Type = t

	imageP := ebiten.NewImage(size, size)
	if t == POSITION_BLACK {
		imageP.Fill(color.Black)
	} else {
		imageP.Fill(color.White)
	}
	position.Image = imageP

	posP := ebiten.GeoM{}
	posP.Translate((float64(x)), (float64(y)))
	imageOptionsP := ebiten.DrawImageOptions{}
	imageOptionsP.GeoM = posP
	position.ImageOptions = &imageOptionsP

	return &position
}

func (p *Position) Draw(screen *ebiten.Image) {
	screen.DrawImage(p.Image, p.ImageOptions)
	if p.Selected {
		imageS := ebiten.NewImage(p.Size, p.Size)
		imageS.Fill(color.RGBA{G: 200})

		pos := ebiten.GeoM{}
		pos.Translate((float64(p.X)), (float64(p.Y)))
		imageOptions := ebiten.DrawImageOptions{}
		imageOptions.GeoM = pos

		screen.DrawImage(imageS, &imageOptions)
	}
}
