package match

import (
	"godama/board"
	"godama/utils"

	"github.com/hajimehoshi/ebiten/v2"
)

type StateGame uint8

const (
	PRE_SELECT_PIECE = iota
	POS_SELECT_PIECE
	MOVE
)

type Match struct {
	StateActual            StateGame
	PlayerActual           board.Player
	PieceSelected          *board.Piece
	PositionSelectedToMove *board.Position
	LastPositionClicked    *board.Position
}

func NewMatch(stateInitial StateGame, playerInitial board.Player) *Match {
	return &Match{
		StateActual:  stateInitial,
		PlayerActual: playerInitial,
	}
}

func ProcessStatePreSelectPiece(matchGame *Match, boardGame *board.Board) error {
	// capturar os dados do mouse
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
		return ErrMouseNotPressed
	}

	x, y := ebiten.CursorPosition()
	position, err := boardGame.GetPosition(x, y)
	if err != nil {
		return err
	}

	piece, err := boardGame.GetPieceByPosition(position)
	if err != nil {
		return err
	}

	// TODO verificar se peça é valida
	// peça valida é que tem posiçoes pra jogar
	// se tiver uma peça que possa comer peça adversaria, so ela e
	// demais assim, sao validas

	// validar a peça e o jogador
	if piece.Player != matchGame.PlayerActual {
		return ErrPieceOtherPlayer
	}

	// se estiver ok, selecionar posição
	boardGame.SelectPosition(x, y)
	matchGame.PieceSelected = piece

	// atualizar match
	if matchGame.StateActual == PRE_SELECT_PIECE {
		matchGame.StateActual = POS_SELECT_PIECE
		utils.GetLog().Info("State : PRE_SELECT_PIECE -> POS_SELECT_PIECE")
	} else {
		return ErrInternalStateIncorrect
	}

	return nil
}

func ProcessStatePosSelectPiece(matchGame *Match, boardGame *board.Board) error {
	// capturar os dados do mouse
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButton0) {
		return ErrMouseNotPressed
	}

	x, y := ebiten.CursorPosition()
	position, err := boardGame.GetPosition(x, y)
	if err != nil {
		return err
	}

	// validar se posição é valida
	if matchGame.PieceSelected == nil {
		// TODO erro aqui
		return nil
	}
	positionsMove := matchGame.PieceSelected.GetPositionsMove(boardGame)
	positionIsValid := false

	for _, p := range positionsMove {
		if p.Id == position.Id {
			positionIsValid = true
			break
		}
	}

	// atualizar match
	if !positionIsValid {
		if matchGame.StateActual == POS_SELECT_PIECE {
			matchGame.StateActual = PRE_SELECT_PIECE
			boardGame.DeselectAll()
			utils.GetLog().Info("State : POS_SELECT_PIECE -> PRE_SELECT_PIECE")
		} else {
			return ErrInternalStateIncorrect
		}

		return ErrPositionSelectToMoveIsInvalid
	} // else !positionIsValid && matchGame.playedSeries
		// nao faz nada
		// return nil
		// TODO

	matchGame.PositionSelectedToMove = position
	if matchGame.StateActual == POS_SELECT_PIECE {
		matchGame.StateActual = MOVE
		utils.GetLog().Info("State : POS_SELECT_PIECE -> MOVE")
	} else {
		return ErrInternalStateIncorrect
	}

	return nil
}

func ProcessStateMove(matchGame *Match, boardGame *board.Board) error {
	// verifica se come peça
	x_piece, y_piece := matchGame.PieceSelected.Board_x, matchGame.PieceSelected.Board_y
	x_pos, y_pos := matchGame.PositionSelectedToMove.Board_x, matchGame.PositionSelectedToMove.Board_y
	hasPiece, pieceToEat := boardGame.HasPieceBetweenPositions(x_piece, y_piece, x_pos, y_pos)

	// se tem peça para comer, remove
	if hasPiece {
		boardGame.RemovePiece(pieceToEat)
	}

	// atualiza posicao da peça selecionada
	matchGame.PieceSelected.Board_x = x_pos
	matchGame.PieceSelected.Board_y = y_pos

	// atualiza estado e tabuleiro do jogo
	boardGame.DeselectAll()
	matchGame.PositionSelectedToMove = nil

	// TODO
	// se tem mais peça adversaria pra comer
		// seleciona a posição de PieceSelected
		// estado vai pra POS_SELECT_PIECE
		// setar matchGame.playedSeries = true
	// senao
		// setar PieceSelected = nil
		// setar matchGame.playedSeries = false
		// estado vai pra PRE_SELECT_PIECE
		// mudar player

	return nil
}