package main

import (
	"fmt"
	"godama/board"
	"godama/match"
	"godama/utils"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	SCREEN_WIDTH  = 720
	SCREEN_HEIGHT = 720
)

var (
	BoardGame  *board.Board
	StateMatch *match.Match
)

func clickedNewPosition(stateMatch *match.Match, boardGame *board.Board) bool {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
		x, y := ebiten.CursorPosition()
		positionClicked, err := boardGame.GetPosition(x, y)
		if err != nil {
			utils.GetLog().Error(err.Error())
			return false
		}

		if stateMatch.LastPositionClicked == nil || positionClicked != stateMatch.LastPositionClicked {
			utils.GetLog().Info(fmt.Sprintf("New Position clicked in x = %d - y = %d", positionClicked.Board_x, positionClicked.Board_y))
			stateMatch.LastPositionClicked = positionClicked
			return true
		}
	}
	return false
}

type Game struct{}

func (g *Game) Update() error {
	clickedNewPosition := clickedNewPosition(StateMatch, BoardGame)
	if StateMatch.StateActual == match.PRE_SELECT_PIECE && clickedNewPosition {
		match.ProcessStatePreSelectPiece(StateMatch, BoardGame)
	} else if StateMatch.StateActual == match.POS_SELECT_PIECE && clickedNewPosition {
		match.ProcessStatePosSelectPiece(StateMatch, BoardGame)
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	BoardGame.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return SCREEN_WIDTH, SCREEN_HEIGHT
}

func main() {
	ebiten.SetWindowSize(SCREEN_WIDTH, SCREEN_HEIGHT)
	ebiten.SetWindowTitle("godama")

	BoardGame = board.NewBoard()
	StateMatch = match.NewMatch(match.PRE_SELECT_PIECE, board.PLAYER_ONE)

	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
