package engine

var whitePawnAttackTable = initWhitePawnAttacks()
var blackPawnAttackTable = initBlackPawnAttacks()
var knightAttackTable = initKnightAttacks()
var kingAttackTable = initKingAttacks()

func genWhitePawnAttacks(pawns bitboard) bitboard {
	westAttacks := shiftNW(pawns)
	eastAttacks := shiftNE(pawns)
	return westAttacks | eastAttacks
}

func genBlackPawnAttacks(pawns bitboard) bitboard {
	westAttacks := shiftSW(pawns)
	eastAttacks := shiftSE(pawns)
	return westAttacks | eastAttacks
}

func genKnightAttacks(knights bitboard) bitboard {
	return shiftNNE(knights) | shiftNEE(knights) | shiftNNW(knights) | shiftNWW(knights) | shiftSSE(knights) | shiftSEE(knights) | shiftSSW(knights) | shiftSWW(knights)
}

func genKingAttacks(king bitboard) bitboard {
	attacks := king | shiftE(king) | shiftW(king)
	return attacks | shiftN(attacks) | shiftS(attacks)
}

func initWhitePawnAttacks() [squareCount]bitboard {
	var table [squareCount]bitboard

	for sq := range squareCount {
		table[sq] = genWhitePawnAttacks(bitboardOf(square(sq)))
	}

	return table
}

func initBlackPawnAttacks() [squareCount]bitboard {
	var table [squareCount]bitboard

	for sq := range squareCount {
		table[sq] = genBlackPawnAttacks(bitboardOf(square(sq)))
	}

	return table
}

func initKnightAttacks() [squareCount]bitboard {
	var table [squareCount]bitboard

	for sq := range squareCount {
		table[sq] = genKnightAttacks(bitboardOf(square(sq)))
	}

	return table
}

func initKingAttacks() [squareCount]bitboard {
	var table [squareCount]bitboard

	for sq := range squareCount {
		table[sq] = genKingAttacks(bitboardOf(square(sq)))
	}

	return table
}

func whitePawnAttacks(sq square) bitboard {
	return whitePawnAttackTable[sq]
}

func blackPawnAttacks(sq square) bitboard {
	return blackPawnAttackTable[sq]
}

func knightAttacks(sq square) bitboard {
	return knightAttackTable[sq]
}

func kingAttacks(sq square) bitboard {
	return kingAttackTable[sq]
}
