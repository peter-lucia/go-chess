package engine

import "fmt"

type Piece struct {
	CellType Cell
}

func (p Piece) validMove(startRow int, startCol int, rowDy int, colDx int, board *Board) (bool, error) {
	/*
		Check if the provided move parameters constitutes a valid move
	*/

	newRow := startRow + rowDy
	newCol := startCol + colDx
	fmt.Println("Board UUID", board.Uuid.String())
	if board.CheckMate {
		// the game is over
		return false, nil
	}
	moveByCorrectPlayer, _ := board.moveByCorrectPlayer(p)
	fmt.Println("Move by correct player", moveByCorrectPlayer)
	if !moveByCorrectPlayer {
		return false, nil
	}
	moveWithinBounds, _ := board.moveIsWithinBoardBounds(newRow, newCol)
	fmt.Println("Move within bounds", moveWithinBounds)
	if !moveWithinBounds {
		return false, nil
	}
	moveValidForPiece, _ := board.moveIsValidForPiece(p, startRow, startCol, rowDy, colDx)
	fmt.Println("Move valid for piece", moveValidForPiece)
	if !moveValidForPiece {
		return false, nil
	}
	moveReachesEmptyCellOrOpponent, _ := board.moveReachesEmptyCellOrOpponent(p, startRow, startCol, rowDy, colDx)
	fmt.Println("Move reaches empty cell or opponent", moveReachesEmptyCellOrOpponent)
	if !moveReachesEmptyCellOrOpponent {
		return false, nil
	}
	moveCauseSelfCheck, _ := board.movePutsMovingPlayersKingInCheck(p, startRow, startCol, rowDy, colDx)
	fmt.Println("Move causes self check", moveCauseSelfCheck)
	if moveCauseSelfCheck {
		return false, nil

	}
	moveJumpsPiecesCorrectly, _ := board.moveJumpsPiecesCorrectly(p, startRow, startCol, rowDy, colDx)
	fmt.Println("Move jumps pieces correctly", moveJumpsPiecesCorrectly)
	if !moveJumpsPiecesCorrectly {
		return false, nil
	}

	board.printGame()
	return moveByCorrectPlayer && moveWithinBounds && moveValidForPiece && moveReachesEmptyCellOrOpponent && !moveCauseSelfCheck && moveJumpsPiecesCorrectly, nil
}

func (p *Piece) Move(startRow int, startCol int, rowDy int, colDx int, board *Board) (bool, Board, error) {
	/*
		Move the piece on the chess board
	*/

	validMove, err := p.validMove(startRow, startCol, rowDy, colDx, board)
	if err != nil {
		return false, *board, err
	}

	if validMove {
		board.State[startRow][startCol] = Piece{CellType: Empty}
		board.State[startRow+rowDy][startCol+colDx] = *p
		board.promotePawns()
	} else {
		return false, *board, nil
	}

	// switch turns first: checkmate is evaluated for the player who must move next
	board.IsPlayer1Turn = !board.IsPlayer1Turn
	board.CheckMate, board.Winner, _ = board.isCheckmate()

	return true, *board, nil
}

func (p Piece) hasKingInCheck(b Board, pieceRow int, pieceCol int) (bool, error) {

	// See if moving the piece to the king's position is a valid move for the piece
	p1KingRow, p1KingCol, p2KingRow, p2KingCol, _ := b.GetPositionsOfKings()

	isP1, _ := p.isPlayer1()

	rowDy := p2KingRow - pieceRow
	colDx := p2KingCol - pieceCol
	if !isP1 {
		rowDy = p1KingRow - pieceRow
		colDx = p1KingCol - pieceCol
	}
	if (isP1 && p2KingRow == -1) || (!isP1 && p1KingRow == -1) {
		// the opponent's king isn't on the board
		return false, nil
	}
	// evaluate in order and stop early: later checks index the board and assume earlier ones passed
	if validForPiece, _ := b.moveIsValidForPiece(p, pieceRow, pieceCol, rowDy, colDx); !validForPiece {
		return false, nil
	}
	if reaches, _ := b.moveReachesEmptyCellOrOpponent(p, pieceRow, pieceCol, rowDy, colDx); !reaches {
		return false, nil
	}
	moveJumpsPiecesCorrectly, _ := b.moveJumpsPiecesCorrectly(p, pieceRow, pieceCol, rowDy, colDx)
	return moveJumpsPiecesCorrectly, nil

}

func (p Piece) isPlayer1() (bool, error) {
	return p.CellType > Empty && p.CellType <= P1Pawn, nil
}
