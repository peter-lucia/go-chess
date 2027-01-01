package test_engine

import (
	"github.com/peter-lucia/go-chess/engine"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestCheckMate(t *testing.T) {
	board, err := engine.NewBoard()
	if err != nil {
		t.Error(err)
	}

	var moves [][]string
	moves = append(moves, []string{"f2", "f3"})
	moves = append(moves, []string{"e7", "e5"})
	moves = append(moves, []string{"g2", "g4"})
	moves = append(moves, []string{"d8", "h4"})

	for i := 0; i < len(moves); i++ {
		move := moves[i]
		row1, col1, _ := engine.ConvertUICoordsToEngineCoords(move[0])
		row2, col2, _ := engine.ConvertUICoordsToEngineCoords(move[1])

		p := board.State[row1][col1]
		success, _, err := p.Move(row1, col1, row2-row1, col2-col1, &board)

		if err != nil {
			t.Error(err)
		}

		if success != true {
			t.Errorf("Failed to move %s to %s", move[0], move[1])
		}

	}

	assert.True(t, board.CheckMate)
	assert.Equal(t, "Player 2", board.Winner)

}

func TestCheck(t *testing.T) {
	board, err := engine.NewBoard()
	if err != nil {
		t.Error(err)
	}

	var moves [][]string
	moves = append(moves, []string{"e2", "e3"})
	moves = append(moves, []string{"d7", "d6"})
	moves = append(moves, []string{"f1", "b5"})

	for i := 0; i < len(moves); i++ {
		move := moves[i]
		row1, col1, _ := engine.ConvertUICoordsToEngineCoords(move[0])
		row2, col2, _ := engine.ConvertUICoordsToEngineCoords(move[1])

		p := board.State[row1][col1]
		success, _, err := p.Move(row1, col1, row2-row1, col2-col1, &board)

		if err != nil {
			t.Error(err)
		}

		if success != true {
			t.Errorf("Failed to move %s to %s", move[0], move[1])
		}

	}

	assert.False(t, board.CheckMate)
	assert.False(t, board.IsPlayer1Turn)
}

// playMoves applies moves given in UI coordinates (e.g. {"e2", "e4"}) and returns whether each succeeded
func playMoves(board *engine.Board, moves [][]string) []bool {
	var results []bool
	for _, move := range moves {
		row1, col1, _ := engine.ConvertUICoordsToEngineCoords(move[0])
		row2, col2, _ := engine.ConvertUICoordsToEngineCoords(move[1])
		p := board.State[row1][col1]
		success, _, _ := p.Move(row1, col1, row2-row1, col2-col1, board)
		results = append(results, success)
	}
	return results
}

// emptyBoard returns a board with only the two kings, white on a1 and black on h8
func emptyBoard() engine.Board {
	board := engine.Board{IsPlayer1Turn: true, Winner: "none"}
	board.State[0][0] = engine.Piece{CellType: engine.P1King}
	board.State[7][7] = engine.Piece{CellType: engine.P2King}
	return board
}

func TestPawnCannotMoveBackwards(t *testing.T) {
	board := emptyBoard()
	board.State[6][3] = engine.Piece{CellType: engine.P1Pawn} // white pawn on d7
	assert.Equal(t, []bool{false}, playMoves(&board, [][]string{{"d7", "d5"}}))
	assert.Equal(t, engine.P1Pawn, board.State[6][3].CellType)
}

func TestPawnDoubleMoveOnlyStraightFromStart(t *testing.T) {
	board, _ := engine.NewBoard()
	board.State[3][0] = engine.Piece{CellType: engine.P2Horse} // black knight on a4
	board.State[1][2] = engine.Piece{CellType: engine.Empty}   // clear c2 so the path to a4 is open
	board.State[1][3] = engine.Piece{CellType: engine.Empty}   // clear d2
	assert.Equal(t, []bool{false}, playMoves(&board, [][]string{{"e2", "a4"}}))
	assert.Equal(t, []bool{true, true, false}, playMoves(&board, [][]string{{"e2", "e4"}, {"e7", "e5"}, {"e4", "e6"}}))
}

func TestPawnDoesNotGivePhantomCheck(t *testing.T) {
	board := emptyBoard()
	board.State[7][7] = engine.Piece{CellType: engine.Empty}
	board.State[3][7] = engine.Piece{CellType: engine.P2King} // black king on h4
	board.State[1][3] = engine.Piece{CellType: engine.P1Pawn} // white pawn on d2
	board.IsPlayer1Turn = false
	assert.Equal(t, []bool{true}, playMoves(&board, [][]string{{"h4", "g4"}}))
}

func TestPawnPromotesToQueen(t *testing.T) {
	board := emptyBoard()
	board.State[6][3] = engine.Piece{CellType: engine.P1Pawn} // white pawn on d7
	assert.Equal(t, []bool{true}, playMoves(&board, [][]string{{"d7", "d8"}}))
	assert.Equal(t, engine.P1Queen, board.State[7][3].CellType)
}

func TestPawnPromotesOnFlippedBoard(t *testing.T) {
	board := emptyBoard()
	board.BoardIsFlipped = true
	board.State[1][3] = engine.Piece{CellType: engine.P1Pawn} // white pawn, moving down the flipped board
	assert.Equal(t, []bool{true}, playMoves(&board, [][]string{{"d2", "d1"}}))
	assert.Equal(t, engine.P1Queen, board.State[0][3].CellType)
}

func TestNoMovesAfterCheckmate(t *testing.T) {
	board, _ := engine.NewBoard()
	playMoves(&board, [][]string{{"f2", "f3"}, {"e7", "e5"}, {"g2", "g4"}, {"d8", "h4"}})
	assert.True(t, board.CheckMate)
	assert.Equal(t, []bool{false}, playMoves(&board, [][]string{{"a2", "a3"}}))
}

func TestCheckWithoutWhiteKingDoesNotPanic(t *testing.T) {
	board := emptyBoard()
	board.State[0][0] = engine.Piece{CellType: engine.Empty}  // no white king
	board.State[0][1] = engine.Piece{CellType: engine.P1Rook} // white rook on b1
	assert.NotPanics(t, func() {
		assert.Equal(t, []bool{true}, playMoves(&board, [][]string{{"b1", "b8"}})) // rook checks the black king
	})
	assert.False(t, board.CheckMate)
}
