package test_engine

import (
	"testing"

	"github.com/peter-lucia/go-chess/engine"
	"github.com/stretchr/testify/assert"
)

func TestFENIsTheSameWhenFlipped(t *testing.T) {
	board, _ := engine.NewBoard()
	assert.Equal(t, "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w - - 0 1", board.FEN())
	assert.NoError(t, board.PlayUCI("e2e4"))
	want := "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b - - 0 1"
	assert.Equal(t, want, board.FEN())
	flipped, _ := engine.FlipBoard(board)
	assert.Equal(t, want, flipped.FEN())
}

func TestPlayUCIOnFlippedBoard(t *testing.T) {
	board, _ := engine.NewBoard()
	board, _ = engine.FlipBoard(board)
	assert.NoError(t, board.PlayUCI("e2e4"))
	assert.NoError(t, board.PlayUCI("g8f6"))
	assert.Equal(t, "rnbqkb1r/pppppppp/5n2/8/4P3/8/PPPP1PPP/RNBQKBNR w - - 0 1", board.FEN())
}

func TestPlayUCIRejectsBadMoves(t *testing.T) {
	board, _ := engine.NewBoard()
	before := board.FEN()
	for _, move := range []string{"", "0000", "(none)", "e2e5", "e7e5", "z9a1"} {
		assert.Error(t, board.PlayUCI(move), move)
	}
	assert.Equal(t, before, board.FEN())
}

func TestPlayUCIUnderpromotes(t *testing.T) {
	board := emptyBoard()
	board.State[6][3] = engine.Piece{CellType: engine.P1Pawn} // white pawn on d7
	assert.NoError(t, board.PlayUCI("d7d8n"))
	assert.Equal(t, engine.P1Horse, board.State[7][3].CellType)
}

func TestStalemate(t *testing.T) {
	board := emptyBoard()                                      // white king a1, black king h8
	board.State[5][6] = engine.Piece{CellType: engine.P1Queen} // white queen on g6
	assert.False(t, board.IsStalemate())
	board.IsPlayer1Turn = false
	assert.True(t, board.IsStalemate())
	board.State[5][6] = engine.Piece{CellType: engine.P1Rook} // now h7 is free
	assert.False(t, board.IsStalemate())
}
