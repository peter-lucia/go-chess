package engine

import "math"

// CastlingRights records which castling moves are still possible: a right is
// lost for good once that king or rook has moved, or the rook is captured.
type CastlingRights struct {
	P1KingSide, P1QueenSide, P2KingSide, P2QueenSide bool
}

// String gives the rights as written in a FEN, such as "KQkq" or "-".
func (c CastlingRights) String() string {
	s := ""
	if c.P1KingSide {
		s += "K"
	}
	if c.P1QueenSide {
		s += "Q"
	}
	if c.P2KingSide {
		s += "k"
	}
	if c.P2QueenSide {
		s += "q"
	}
	if s == "" {
		return "-"
	}
	return s
}

func isCastlingAttempt(p Piece, rowDy int, colDx int) bool {
	return (p.CellType == P1King || p.CellType == P2King) && rowDy == 0 && (colDx == 2 || colDx == -2)
}

// castlingRookCol returns the column of the rook that castles with a king moving colDx columns.
func castlingRookCol(colDx int) int {
	if colDx > 0 {
		return 7
	}
	return 0
}

func (b Board) canCastle(p Piece, startRow int, startCol int, colDx int) bool {
	isP1, _ := p.isPlayer1()
	rookCol := castlingRookCol(colDx)
	home, rook := "e1", P1Rook
	if !isP1 {
		home, rook = "e8", P2Rook
	}
	if b.squareName(startRow, startCol) != home || b.State[startRow][rookCol].CellType != rook {
		return false
	}

	right := false
	switch b.squareName(startRow, rookCol) {
	case "a1":
		right = b.Castling.P1QueenSide
	case "h1":
		right = b.Castling.P1KingSide
	case "a8":
		right = b.Castling.P2QueenSide
	case "h8":
		right = b.Castling.P2KingSide
	}
	if !right {
		return false
	}

	step := colDx / 2
	for col := startCol + step; col != rookCol; col += step {
		if b.State[startRow][col].CellType != Empty {
			return false
		}
	}

	// the king can't castle out of, through or into check
	if p1InCheck, p2InCheck, _ := b.isEitherKingInCheck(); (isP1 && p1InCheck) || (!isP1 && p2InCheck) {
		return false
	}
	for _, dx := range []int{step, colDx} {
		if inCheck, _ := b.movePutsMovingPlayersKingInCheck(p, startRow, startCol, 0, dx); inCheck {
			return false
		}
	}
	return true
}

// movePieces moves a piece, plus the rook when castling, and removes a pawn
// captured en passant. It doesn't check the move or update anything else.
func (b *Board) movePieces(p Piece, startRow int, startCol int, rowDy int, colDx int) {
	endRow, endCol := startRow+rowDy, startCol+colDx
	isPawn := p.CellType == P1Pawn || p.CellType == P2Pawn
	if isPawn && colDx != 0 && b.State[endRow][endCol].CellType == Empty {
		b.State[startRow][endCol] = Piece{CellType: Empty}
	}
	b.State[startRow][startCol] = Piece{CellType: Empty}
	b.State[endRow][endCol] = p
	if isCastlingAttempt(p, rowDy, colDx) {
		rookCol := castlingRookCol(colDx)
		b.State[startRow][startCol+colDx/2] = b.State[startRow][rookCol]
		b.State[startRow][rookCol] = Piece{CellType: Empty}
	}
}

// play makes a move already known to be legal and works out whether the game
// is over. promotion is the piece a pawn becomes: 'q', 'r', 'b' or 'n'.
func (b *Board) play(p Piece, startRow int, startCol int, rowDy int, colDx int, promotion byte) {
	endRow, endCol := startRow+rowDy, startCol+colDx
	from, to := b.squareName(startRow, startCol), b.squareName(endRow, endCol)
	isPawn := p.CellType == P1Pawn || p.CellType == P2Pawn
	irreversible := isPawn || b.State[endRow][endCol].CellType != Empty

	b.movePieces(p, startRow, startCol, rowDy, colDx)
	move := from + to
	if isPawn && endRow == b.pawnPromotionRow(p) {
		b.promotePawns()
		if promotion != 'q' {
			b.State[endRow][endCol] = promotedPiece(p, promotion)
		}
		move += string(promotion)
	}
	// copied, so that boards copied earlier never share new entries
	b.Moves = append(b.Moves[:len(b.Moves):len(b.Moves)], move)

	for _, square := range []string{from, to} {
		switch square {
		case "a1":
			b.Castling.P1QueenSide = false
		case "h1":
			b.Castling.P1KingSide = false
		case "a8":
			b.Castling.P2QueenSide = false
		case "h8":
			b.Castling.P2KingSide = false
		case "e1":
			b.Castling.P1KingSide, b.Castling.P1QueenSide = false, false
		case "e8":
			b.Castling.P2KingSide, b.Castling.P2QueenSide = false, false
		}
	}

	b.IsPlayer1Turn = !b.IsPlayer1Turn
	b.EnPassant = ""
	if isPawn && math.Abs(float64(rowDy)) == 2 {
		b.allowEnPassant(endRow, endCol, startRow+rowDy/2)
	}

	if irreversible {
		b.HalfmoveClock = 0
		b.history = nil
	} else {
		b.HalfmoveClock++
	}
	b.history = append(b.history[:len(b.history):len(b.history)], b.positionKey())

	// checkmate is evaluated for the player who must move next, and comes before any draw
	b.CheckMate, b.Winner, _ = b.isCheckmate()
	b.Draw = ""
	if !b.CheckMate {
		b.Draw = b.drawReason()
	}
}

// allowEnPassant records the square behind a pawn that has just moved two
// squares, but only if an opposing pawn can legally capture there. Otherwise
// two identical positions could look different when counting repetitions.
func (b *Board) allowEnPassant(pawnRow int, pawnCol int, targetRow int) {
	pawnIsP1, _ := b.State[pawnRow][pawnCol].isPlayer1()
	attacker := P1Pawn
	if pawnIsP1 {
		attacker = P2Pawn
	}
	b.EnPassant = b.squareName(targetRow, pawnCol)
	for _, col := range []int{pawnCol - 1, pawnCol + 1} {
		if col < 0 || col > 7 || b.State[pawnRow][col].CellType != attacker {
			continue
		}
		if legal, _ := b.isLegalMove(b.State[pawnRow][col], pawnRow, col, targetRow-pawnRow, pawnCol-col); legal {
			return
		}
	}
	b.EnPassant = ""
}

func promotedPiece(pawn Piece, promotion byte) Piece {
	isP1, _ := pawn.isPlayer1()
	pieces := map[byte]Cell{'q': P2Queen, 'r': P2Rook, 'b': P2Bishop, 'n': P2Horse}
	if isP1 {
		pieces = map[byte]Cell{'q': P1Queen, 'r': P1Rook, 'b': P1Bishop, 'n': P1Horse}
	}
	return Piece{CellType: pieces[promotion]}
}

// drawReason returns why the game is drawn, or "" if it isn't. Threefold
// repetition and the 50-move rule end the game at once, without a claim.
func (b Board) drawReason() string {
	repeats := 0
	for _, key := range b.history {
		if key == b.positionKey() {
			repeats++
		}
	}
	switch {
	case b.isStalemate():
		return "stalemate"
	case b.hasInsufficientMaterial():
		return "insufficient material"
	case repeats >= 3:
		return "threefold repetition"
	case b.HalfmoveClock >= 100:
		return "50-move rule"
	}
	return ""
}

// isStalemate reports whether the player to move has no legal move but isn't in check.
func (b Board) isStalemate() bool {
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

// hasInsufficientMaterial reports positions where checkmate is impossible:
// bare kings, one extra knight or bishop, or only bishops on one square colour.
func (b Board) hasInsufficientMaterial() bool {
	horses, bishops := 0, [2]int{}
	for row := range b.State {
		for col, p := range b.State[row] {
			switch p.CellType {
			case Empty, P1King, P2King:
			case P1Horse, P2Horse:
				horses++
			case P1Bishop, P2Bishop:
				bishops[(row+col)%2]++
			default:
				return false
			}
		}
	}
	if horses > 0 {
		return horses == 1 && bishops[0]+bishops[1] == 0
	}
	return bishops[0] == 0 || bishops[1] == 0
}
