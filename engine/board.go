package engine

type board struct {
	pieces        [sideCount][pieceTypeCount]bitboard
	empty         bitboard
	occupied      bitboard
	epTargets     [sideCount]bitboard
	kingCastle    [sideCount]bool
	queenCastle   [sideCount]bool
	halfMoveClock uint16
	fullMoveCount uint16
	turn          color
}

func (b *board) pieceSet(pType pieceType, turn color) bitboard {
	return b.pieces[turn][pType]
}
