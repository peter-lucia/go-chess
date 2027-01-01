package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// fromFEN sets up a position, optionally turned round as for a player with Black.
func fromFEN(t *testing.T, fen string, flipped bool) Board {
	t.Helper()
	f := strings.Fields(fen)
	b := Board{BoardIsFlipped: flipped, IsPlayer1Turn: f[1] == "w", Winner: "none"}
	cells := map[rune]Cell{}
	for cell, letter := range fenLetters {
		cells[rune(letter)] = cell
	}
	for i, rank := range strings.Split(f[0], "/") {
		file := 0
		for _, c := range rank {
			if c >= '1' && c <= '8' {
				file += int(c - '0')
				continue
			}
			row, col := b.orient(7-i, file)
			b.State[row][col] = Piece{CellType: cells[c]}
			file++
		}
	}
	b.Castling = CastlingRights{strings.Contains(f[2], "K"), strings.Contains(f[2], "Q"),
		strings.Contains(f[2], "k"), strings.Contains(f[2], "q")}
	if f[3] != "-" {
		b.EnPassant = f[3]
	}
	b.history = []string{b.positionKey()}
	assert.Equal(t, strings.Join(f[:4], " "), b.positionKey())
	return b
}

func legalMoves(b Board) [][5]int {
	var moves [][5]int
	for row := range b.State {
		for col, p := range b.State[row] {
			if mine, _ := b.moveByCorrectPlayer(p); p.CellType == Empty || !mine {
				continue
			}
			for r := 0; r < 8; r++ {
				for c := 0; c < 8; c++ {
					if ok, _ := b.isLegalMove(p, row, col, r-row, c-col); !ok {
						continue
					}
					if (p.CellType == P1Pawn || p.CellType == P2Pawn) && r == b.pawnPromotionRow(p) {
						for _, promotion := range "qrbn" {
							moves = append(moves, [5]int{row, col, r - row, c - col, int(promotion)})
						}
					} else {
						moves = append(moves, [5]int{row, col, r - row, c - col, 'q'})
					}
				}
			}
		}
	}
	return moves
}

func countPositions(b Board, depth int) int {
	moves := legalMoves(b)
	if depth == 1 {
		return len(moves)
	}
	total := 0
	for _, m := range moves {
		next := b
		next.play(next.State[m[0]][m[1]], m[0], m[1], m[2], m[3], byte(m[4]))
		total += countPositions(next, depth-1)
	}
	return total
}

// The number of positions reachable in a few moves is published for these
// test positions, which are chosen to exercise every rule.
// https://www.chessprogramming.org/Perft_Results
func TestLegalMoveCounts(t *testing.T) {
	for _, tc := range []struct {
		name, fen string
		depth     int
		want      int
	}{
		{"start", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 3, 8902},
		{"castling", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
		{"en passant pins", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 4, 43238},
		{"promotion", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 3, 9467},
		{"mixed", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62379},
	} {
		for _, flipped := range []bool{false, true} {
			assert.Equal(t, tc.want, countPositions(fromFEN(t, tc.fen, flipped), tc.depth), "%s flipped=%v", tc.name, flipped)
		}
	}
}

func play(t *testing.T, b *Board, moves string) {
	t.Helper()
	for _, m := range strings.Fields(moves) {
		if !assert.NoError(t, b.PlayUCI(m)) {
			t.FailNow()
		}
	}
}

func TestCastlingMovesTheRook(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		b := fromFEN(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1", flipped)
		play(t, &b, "e1g1 e8c8")
		assert.Equal(t, "2kr3r/8/8/8/8/8/8/R4RK1 w - - 2 2", b.FEN())
	}
}

func TestCastlingRefused(t *testing.T) {
	for name, fen := range map[string]string{
		"right already lost": "4k3/8/8/8/8/8/8/4K2R w - - 0 1",
		"in check":           "4k3/8/8/8/4r3/8/8/4K2R w K - 0 1",
		"through check":      "4k3/8/8/8/5r2/8/8/4K2R w K - 0 1",
		"into check":         "4k3/8/8/8/6r1/8/8/4K2R w K - 0 1",
		"piece in the way":   "4k3/8/8/8/8/8/8/4K1NR w K - 0 1",
	} {
		b := fromFEN(t, fen, false)
		assert.Error(t, b.PlayUCI("e1g1"), name)
	}
}

func TestCastlingRightIsLostAfterTheRookReturns(t *testing.T) {
	b := fromFEN(t, "4k3/p7/8/8/8/8/8/R3K2R w KQ - 0 1", false)
	play(t, &b, "h1h2 a7a6 h2h1 a6a5")
	assert.Error(t, b.PlayUCI("e1g1"))
	play(t, &b, "e1c1")
}

func TestEnPassant(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		b := fromFEN(t, "4k3/3p4/8/4P3/8/8/8/4K2R b - - 0 1", flipped)
		play(t, &b, "d7d5")
		later := b
		play(t, &b, "e5d6")
		assert.Equal(t, "4k3/8/3P4/8/8/8/8/4K2R b - -", b.positionKey())
		// the chance is gone a move later
		play(t, &later, "h1h2 e8e7 h2h1 e7e8")
		assert.Error(t, later.PlayUCI("e5d6"))
	}
}

func TestDraws(t *testing.T) {
	b, _ := NewBoard()
	play(t, &b, "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1")
	assert.Equal(t, "", b.Draw)
	play(t, &b, "f6g8")
	assert.Equal(t, "threefold repetition", b.Draw)
	assert.Error(t, b.PlayUCI("e2e4"), "the game is over")

	b = fromFEN(t, "4k3/8/8/8/8/8/8/4K2R w - - 0 1", false)
	b.HalfmoveClock = 99
	play(t, &b, "h1h2")
	assert.Equal(t, "50-move rule", b.Draw)

	b = fromFEN(t, "7k/8/8/6Q1/8/8/8/K7 w - - 0 1", false)
	play(t, &b, "g5g6")
	assert.Equal(t, "stalemate", b.Draw)
}

func TestCheckmateBeatsThe50MoveRule(t *testing.T) {
	b := fromFEN(t, "6k1/5ppp/8/8/8/8/8/K3R3 w - - 0 1", false)
	b.HalfmoveClock = 99
	play(t, &b, "e1e8")
	assert.True(t, b.CheckMate)
	assert.Equal(t, "", b.Draw)
}

func TestInsufficientMaterial(t *testing.T) {
	for fen, want := range map[string]bool{
		"4k3/8/8/8/8/8/8/4K3 w - - 0 1":     true,
		"4k3/8/8/8/8/8/8/4KN2 w - - 0 1":    true,
		"4k3/8/8/8/8/8/8/4KB2 w - - 0 1":    true,
		"4kb2/8/8/8/8/8/8/2B1K3 w - - 0 1":  true,  // bishops on the same colour
		"2b1k3/8/8/8/8/8/8/2B1K3 w - - 0 1": false, // opposite colours
		"4k3/8/8/8/8/8/8/3NKN2 w - - 0 1":   false,
		"4k3/8/8/8/8/8/4P3/4K3 w - - 0 1":   false,
	} {
		assert.Equal(t, want, fromFEN(t, fen, false).hasInsufficientMaterial(), fen)
	}
}

func TestUCIPositionKeepsTheWholeGame(t *testing.T) {
	b, _ := NewBoard()
	start := b.FEN()
	play(t, &b, "e2e4 e7e5")
	b, _ = FlipBoard(b)
	play(t, &b, "g1f3")
	assert.Equal(t, "fen "+start+" moves e2e4 e7e5 g1f3", b.UCIPosition())
}
