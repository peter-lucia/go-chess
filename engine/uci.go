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
// the board is turned. Castling and en passant are always "-" because this game
// doesn't support them, so an engine won't play them either.
func (b Board) FEN() string {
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
	if b.IsPlayer1Turn {
		sb.WriteString(" w - - 0 1")
	} else {
		sb.WriteString(" b - - 0 1")
	}
	return sb.String()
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

	p := b.State[fromRow][fromCol]
	success, _, err := p.Move(fromRow, fromCol, toRow-fromRow, toCol-fromCol, b)
	if err != nil {
		return err
	}
	if !success {
		return fmt.Errorf("illegal move %q", move)
	}

	// Move always promotes to a queen; swap it if the engine chose another piece.
	if len(move) == 5 && move[4] != 'q' {
		isP1, _ := p.isPlayer1()
		choices := map[byte]Cell{'r': P2Rook, 'b': P2Bishop, 'n': P2Horse}
		if isP1 {
			choices = map[byte]Cell{'r': P1Rook, 'b': P1Bishop, 'n': P1Horse}
		}
		piece, ok := choices[move[4]]
		if !ok {
			return fmt.Errorf("unreadable promotion %q", move)
		}
		b.State[toRow][toCol] = Piece{CellType: piece}
		b.CheckMate, b.Winner, _ = b.isCheckmate()
	}
	return nil
}

// IsStalemate reports whether the player to move has no legal move but isn't in check.
func (b Board) IsStalemate() bool {
	p1InCheck, p2InCheck, _ := b.isEitherKingInCheck()
	if (b.IsPlayer1Turn && p1InCheck) || (!b.IsPlayer1Turn && p2InCheck) {
		return false
	}
	for row := range b.State {
		for col, p := range b.State[row] {
			if p.CellType == Empty {
				continue
			}
			if mine, _ := b.moveByCorrectPlayer(p); !mine {
				continue
			}
			for destRow := range b.State {
				for destCol := range b.State[destRow] {
					if legal, _ := b.isLegalMove(p, row, col, destRow-row, destCol-col); legal {
						return false
					}
				}
			}
		}
	}
	return true
}

// orient converts between real chess squares and the board as shown, which is
// rotated by half a turn when flipped. It works in both directions.
func (b Board) orient(row int, col int) (int, int) {
	if b.BoardIsFlipped {
		return 7 - row, 7 - col
	}
	return row, col
}
