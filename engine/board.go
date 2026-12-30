package engine

const (
	squareCount square = 64
)

type board struct {
	pieces        [sideCount][pieceTypeCount]bitboard
	empty         bitboard
	occupied      bitboard
	epTargets     [sideCount]bitboard
	kingCastle    [sideCount]bool
	queenCastle   [sideCount]bool
	halfMoveClock uint16
	fullMoveCount uint16
	turn          side
}

func (b *board) pieceSet(pType pieceType, color side) bitboard {
	return b.pieces[color][pType]
}
