package engine

import (
	"fmt"
	"strings"
)

var fenLetters = map[Cell]byte{
	P1King: 'K', P1Queen: 'Q', P1Bishop: 'B', P1Horse: 'N', P1Rook: 'R', P1Pawn: 'P',
	P2King: 'k', P2Queen: 'q', P2Bishop: 'b', P2Horse: 'n', P2Rook: 'r', P2Pawn: 'p',
}

// FEN describes the position in the notation chess engines read, whichever way
// the board is turned.
func (b Board) FEN() string {
	return fmt.Sprintf("%s %d %d", b.positionKey(), b.HalfmoveClock, 1+len(b.Moves)/2)
}

// UCIPosition describes the whole game so far, so an engine can see repetitions.
func (b Board) UCIPosition() string {
	if b.StartFEN == "" {
		return "fen " + b.FEN()
	}
	position := "fen " + b.StartFEN
	if len(b.Moves) > 0 {
		position += " moves " + strings.Join(b.Moves, " ")
	}
	return position
}

// positionKey is the part of the FEN that must match for a position to count as repeated.
func (b Board) positionKey() string {
	var sb strings.Builder
	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			row, col := b.orient(rank, file)
			letter, occupied := fenLetters[b.State[row][col].CellType]
			if !occupied {
				empty++
				continue
			}
			if empty > 0 {
				fmt.Fprint(&sb, empty)
				empty = 0
			}
			sb.WriteByte(letter)
		}
		if empty > 0 {
			fmt.Fprint(&sb, empty)
		}
		if rank > 0 {
			sb.WriteByte('/')
		}
	}
	turn, enPassant := "b", "-"
	if b.IsPlayer1Turn {
		turn = "w"
	}
	if b.EnPassant != "" {
		enPassant = b.EnPassant
	}
	return fmt.Sprintf("%s %s %s %s", sb.String(), turn, b.Castling, enPassant)
}

// PlayUCI plays an engine move such as "e2e4" or "e7e8q".
func (b *Board) PlayUCI(move string) error {
	if len(move) != 4 && len(move) != 5 {
		return fmt.Errorf("unreadable move %q", move)
	}
	fromRank, fromFile, _ := ConvertUICoordsToEngineCoords(move[0:2])
	toRank, toFile, _ := ConvertUICoordsToEngineCoords(move[2:4])
	for _, n := range []int{fromRank, fromFile, toRank, toFile} {
		if n < 0 || n > 7 {
			return fmt.Errorf("unreadable move %q", move)
		}
	}
	fromRow, fromCol := b.orient(fromRank, fromFile)
	toRow, toCol := b.orient(toRank, toFile)

	promotion := byte('q')
	if len(move) == 5 {
		promotion = move[4]
		if !strings.ContainsRune("qrbn", rune(promotion)) {
			return fmt.Errorf("unreadable promotion %q", move)
		}
	}

	p := b.State[fromRow][fromCol]
	valid, err := p.validMove(fromRow, fromCol, toRow-fromRow, toCol-fromCol, b)
	if err != nil {
		return err
	}
	if !valid {
		return fmt.Errorf("illegal move %q", move)
	}
	b.play(p, fromRow, fromCol, toRow-fromRow, toCol-fromCol, promotion)
	return nil
}

// squareName is the real name of a square, such as "e4", whichever way the board is turned.
func (b Board) squareName(row int, col int) string {
	rank, file := b.orient(row, col)
	return string([]byte{byte('a' + file), byte('1' + rank)})
}

// orient converts between real chess squares and the board as shown, which is
// rotated by half a turn when flipped. It works in both directions.
func (b Board) orient(row int, col int) (int, int) {
	if b.BoardIsFlipped {
		return 7 - row, 7 - col
	}
	return row, col
}
