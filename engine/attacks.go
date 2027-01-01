package engine

var rayTable, lineTable = initDirectionAttackTables()

func initRankAttacks(rayTable *[directionCount][squareCount]bitboard, lineTable *[axisCount][squareCount]bitboard) {
	var east bitboard = 0x00000000000000FE
	nextRank := rank1
	for sq := range int(squareCount) {
		if sq%8 == 0 {
			nextRank <<= 8
		}

		rayTable[e][sq] = east & ^nextRank
		lineTable[rank][sq] = east & ^nextRank
		east <<= 1
	}

	var west bitboard = 0x7F00000000000000
	nextRank = rank7
	for sq := int(squareCount - 1); sq >= 0; sq-- {
		rayTable[w][sq] = west & ^nextRank
		lineTable[rank][sq] |= west & ^nextRank

		if sq%8 == 0 {
			nextRank >>= 8
		}

		west >>= 1
	}
}

func initFileAttacks(rayTable *[directionCount][squareCount]bitboard, lineTable *[axisCount][squareCount]bitboard) {
	var north bitboard = 0x0101010101010100
	for sq := range int(squareCount) {
		rayTable[n][sq] = north
		lineTable[file][sq] = north
		north <<= 1
	}

	var south bitboard = 0x0080808080808080
	for sq := int(squareCount - 1); sq >= 0; sq-- {
		rayTable[s][sq] = south
		lineTable[file][sq] |= south
		south >>= 1
	}
}

func initDiagAttacks(rayTable *[directionCount][squareCount]bitboard, lineTable *[axisCount][squareCount]bitboard) {
	var northEast bitboard = 0x8040201008040200
	for file := range 8 {
		ray := northEast
		for rank := 0; rank < int(squareCount); rank += 8 {
			rayTable[ne][rank+file] = ray
			lineTable[diag][rank+file] = ray
			ray <<= 8
		}

		northEast = shiftE(northEast)
	}

	var southWest bitboard = 0x0040201008040201
	for file := 7; file >= 0; file-- {
		ray := southWest
		for rank := int(squareCount - 8); rank >= 0; rank -= 8 {
			rayTable[sw][rank+file] = ray
			lineTable[diag][rank+file] |= ray
			ray >>= 8
		}

		southWest = shiftW(southWest)
	}
}

func initAntiDiagAttacks(rayTable *[directionCount][squareCount]bitboard, lineTable *[axisCount][squareCount]bitboard) {
	var northWest bitboard = 0x0102040810204000
	for file := 7; file >= 0; file-- {
		ray := northWest
		for rank := 0; rank < int(squareCount); rank += 8 {
			rayTable[nw][rank+file] = ray
			lineTable[antiDiag][rank+file] = ray
			ray <<= 8
		}

		northWest = shiftW(northWest)
	}

	var southEast bitboard = 0x0002040810204080
	for file := range 8 {
		ray := southEast
		for rank := int(squareCount - 8); rank >= 0; rank -= 8 {
			rayTable[se][rank+file] = ray
			lineTable[antiDiag][rank+file] |= ray
			ray >>= 8
		}

		southEast = shiftE(southEast)
	}
}

func initDirectionAttackTables() ([directionCount][squareCount]bitboard, [axisCount][squareCount]bitboard) {
	var rayTable [directionCount][squareCount]bitboard
	var lineTable [axisCount][squareCount]bitboard

	initRankAttacks(&rayTable, &lineTable)
	initFileAttacks(&rayTable, &lineTable)
	initDiagAttacks(&rayTable, &lineTable)
	initAntiDiagAttacks(&rayTable, &lineTable)

	return rayTable, lineTable
}

var betweenTable = initBetweenTable()

func initBetweenTable() [squareCount][squareCount]bitboard {
	var table [squareCount][squareCount]bitboard

	for sq1 := range squareCount {
		for sq2 := range squareCount {
			bishopIntersect := bishopAttacks(sq1, empty) & bishopAttacks(sq2, empty)
			rookIntersect := rookAttacks(sq1, empty) & rookAttacks(sq2, empty)

			if bishopIntersect != 0 {
				table[sq1][sq2] = bishopIntersect
			} else {
				table[sq1][sq2] = rookIntersect
			}
		}
	}

	return table
}

func fillN(sliders bitboard, empty bitboard) bitboard {
	sliders |= empty & (sliders << 8)
	empty &= empty << 8
	sliders |= empty & (sliders << 16)
	empty &= empty << 16
	sliders |= empty & (sliders << 32)
	return shiftN(sliders)
}

func fillS(sliders bitboard, empty bitboard) bitboard {
	sliders |= empty & (sliders >> 8)
	empty &= empty >> 8
	sliders |= empty & (sliders >> 16)
	empty &= empty >> 16
	sliders |= empty & (sliders >> 32)
	return shiftS(sliders)
}

func fillE(sliders bitboard, empty bitboard) bitboard {
	empty &= notAFile
	sliders |= empty & (sliders << 1)
	empty &= empty << 1
	sliders |= empty & (sliders << 2)
	empty &= empty << 2
	sliders |= empty & (sliders << 4)
	return shiftE(sliders)
}

func fillW(sliders bitboard, empty bitboard) bitboard {
	empty &= notHFile
	sliders |= empty & (sliders >> 1)
	empty &= empty >> 1
	sliders |= empty & (sliders >> 2)
	empty &= empty >> 2
	sliders |= empty & (sliders >> 4)
	return shiftW(sliders)
}

func fillNE(sliders bitboard, empty bitboard) bitboard {
	empty &= notAFile
	sliders |= empty & (sliders << 9)
	empty &= empty << 9
	sliders |= empty & (sliders << 18)
	empty &= empty << 18
	sliders |= empty & (sliders << 36)
	return shiftNE(sliders)
}

func fillNW(sliders bitboard, empty bitboard) bitboard {
	empty &= notHFile
	sliders |= empty & (sliders << 7)
	empty &= empty << 7
	sliders |= empty & (sliders << 14)
	empty &= empty << 14
	sliders |= empty & (sliders << 28)
	return shiftNW(sliders)
}

func fillSE(sliders bitboard, empty bitboard) bitboard {
	empty &= notAFile
	sliders |= empty & (sliders >> 7)
	empty &= empty >> 7
	sliders |= empty & (sliders >> 14)
	empty &= empty >> 14
	sliders |= empty & (sliders >> 28)
	return shiftSE(sliders)
}

func fillSW(sliders bitboard, empty bitboard) bitboard {
	empty &= notHFile
	sliders |= empty & (sliders >> 9)
	empty &= empty >> 9
	sliders |= empty & (sliders >> 18)
	empty &= empty >> 18
	sliders |= empty & (sliders >> 36)
	return shiftSW(sliders)
}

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

func genBishopAttacks(bishops bitboard, empty bitboard) bitboard {
	return fillNE(bishops, empty) | fillNW(bishops, empty) | fillSE(bishops, empty) | fillSW(bishops, empty)
}

func genRookAttacks(rooks bitboard, empty bitboard) bitboard {
	return fillN(rooks, empty) | fillS(rooks, empty) | fillE(rooks, empty) | fillW(rooks, empty)
}

func genKingAttacks(king bitboard) bitboard {
	attacks := king | shiftE(king) | shiftW(king)
	return attacks | shiftN(attacks) | shiftS(attacks)
}

var whitePawnAttackTable = initWhitePawnAttacks()
var blackPawnAttackTable = initBlackPawnAttacks()
var knightAttackTable = initKnightAttacks()
var kingAttackTable = initKingAttacks()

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

// Magic number values, taken from Aurora-Chess-Engine: https://github.com/kjljixx/Aurora-Chess-Engine/blob/main/lookup.h
var rookMagics = [squareCount]bitboard{
	0xa8002c000108020, 0x6c00049b0002001, 0x100200010090040, 0x2480041000800801, 0x280028004000800,
	0x900410008040022, 0x280020001001080, 0x2880002041000080, 0xa000800080400034, 0x4808020004000,
	0x2290802004801000, 0x411000d00100020, 0x402800800040080, 0xb000401004208, 0x2409000100040200,
	0x1002100004082, 0x22878001e24000, 0x1090810021004010, 0x801030040200012, 0x500808008001000,
	0xa08018014000880, 0x8000808004000200, 0x201008080010200, 0x801020000441091, 0x800080204005,
	0x1040200040100048, 0x120200402082, 0xd14880480100080, 0x12040280080080, 0x100040080020080,
	0x9020010080800200, 0x813241200148449, 0x491604001800080, 0x100401000402001, 0x4820010021001040,
	0x400402202000812, 0x209009005000802, 0x810800601800400, 0x4301083214000150, 0x204026458e001401,
	0x40204000808000, 0x8001008040010020, 0x8410820820420010, 0x1003001000090020, 0x804040008008080,
	0x12000810020004, 0x1000100200040208, 0x430000a044020001, 0x280009023410300, 0xe0100040002240,
	0x200100401700, 0x2244100408008080, 0x8000400801980, 0x2000810040200, 0x8010100228810400,
	0x2000009044210200, 0x4080008040102101, 0x40002080411d01, 0x2005524060000901, 0x502001008400422,
	0x489a000810200402, 0x1004400080a13, 0x4000011008020084, 0x26002114058042,
}

var bishopMagics = [squareCount]bitboard{
	0x89a1121896040240, 0x2004844802002010, 0x2068080051921000, 0x62880a0220200808, 0x4042004000000,
	0x100822020200011, 0xc00444222012000a, 0x28808801216001, 0x400492088408100, 0x201c401040c0084,
	0x840800910a0010, 0x82080240060, 0x2000840504006000, 0x30010c4108405004, 0x1008005410080802,
	0x8144042209100900, 0x208081020014400, 0x4800201208ca00, 0xf18140408012008, 0x1004002802102001,
	0x841000820080811, 0x40200200a42008, 0x800054042000, 0x88010400410c9000, 0x520040470104290,
	0x1004040051500081, 0x2002081833080021, 0x400c00c010142, 0x941408200c002000, 0x658810000806011,
	0x188071040440a00, 0x4800404002011c00, 0x104442040404200, 0x511080202091021, 0x4022401120400,
	0x80c0040400080120, 0x8040010040820802, 0x480810700020090, 0x102008e00040242, 0x809005202050100,
	0x8002024220104080, 0x431008804142000, 0x19001802081400, 0x200014208040080, 0x3308082008200100,
	0x41010500040c020, 0x4012020c04210308, 0x208220a202004080, 0x111040120082000, 0x6803040141280a00,
	0x2101004202410000, 0x8200000041108022, 0x21082088000, 0x2410204010040, 0x40100400809000,
	0x822088220820214, 0x40808090012004, 0x910224040218c9, 0x402814422015008, 0x90014004842410,
	0x1000042304105, 0x10008830412a00, 0x2520081090008908, 0x40102000a0a60140,
}

var rookIndexBits = [squareCount]square{
	12, 11, 11, 11, 11, 11, 11, 12,
	11, 10, 10, 10, 10, 10, 10, 11,
	11, 10, 10, 10, 10, 10, 10, 11,
	11, 10, 10, 10, 10, 10, 10, 11,
	11, 10, 10, 10, 10, 10, 10, 11,
	11, 10, 10, 10, 10, 10, 10, 11,
	11, 10, 10, 10, 10, 10, 10, 11,
	12, 11, 11, 11, 11, 11, 11, 12,
}

var bishopIndexBits = [squareCount]square{
	6, 5, 5, 5, 5, 5, 5, 6,
	5, 5, 5, 5, 5, 5, 5, 5,
	5, 5, 7, 7, 7, 7, 5, 5,
	5, 5, 7, 9, 9, 7, 5, 5,
	5, 5, 7, 9, 9, 7, 5, 5,
	5, 5, 7, 7, 7, 7, 5, 5,
	5, 5, 5, 5, 5, 5, 5, 5,
	6, 5, 5, 5, 5, 5, 5, 6,
}

func genBishopOccMask(sq square) bitboard {
	mask := ray(ne, sq) & notRank8 & notHFile
	mask |= ray(nw, sq) & notRank8 & notAFile
	mask |= ray(se, sq) & notRank1 & notHFile
	mask |= ray(sw, sq) & notRank1 & notAFile

	return mask
}

func genRookOccMask(sq square) bitboard {
	mask := ray(n, sq) & notRank8
	mask |= ray(s, sq) & notRank1
	mask |= ray(e, sq) & notHFile
	mask |= ray(w, sq) & notAFile

	return mask
}

type magicEntry struct {
	magic   bitboard
	occMask bitboard
	shift   square
	offset  int
}

var bishopMagicInfo, offset = initBishopMagicInfo()
var rookMagicInfo = initRookMagicInfo(offset)

func initBishopMagicInfo() ([squareCount]magicEntry, int) {
	var table [squareCount]magicEntry
	var offset = 0

	for sq := range squareCount {
		table[sq] = magicEntry{
			magic:   bishopMagics[sq],
			occMask: genBishopOccMask(sq),
			shift:   squareCount - bishopIndexBits[sq],
			offset:  offset,
		}

		offset += 1 << bishopIndexBits[sq]
	}

	return table, offset
}

func initRookMagicInfo(offset int) [squareCount]magicEntry {
	var table [squareCount]magicEntry

	for sq := range squareCount {
		table[sq] = magicEntry{
			magic:   rookMagics[sq],
			occMask: genRookOccMask(sq),
			shift:   squareCount - rookIndexBits[sq],
			offset:  offset,
		}

		offset += 1 << rookIndexBits[sq]
	}

	return table
}

const magicTableSize = 107648

var magicTable = initMagicTable()

func initMagicTable() [magicTableSize]bitboard {
	var table [magicTableSize]bitboard

	for sq := range squareCount {
		entry := bishopMagicInfo[sq]
		var blockers bitboard = 0

		for {
			table[entry.offset+int((blockers*entry.magic)>>entry.shift)] = genBishopAttacks(bitboardOf(sq), ^blockers)

			blockers = (blockers - entry.occMask) & entry.occMask

			if blockers == 0 {
				break
			}
		}
	}

	for sq := range squareCount {
		entry := rookMagicInfo[sq]
		var blockers bitboard = 0

		for {
			table[entry.offset+int((blockers*entry.magic)>>entry.shift)] = genRookAttacks(bitboardOf(sq), ^blockers)

			blockers = (blockers - entry.occMask) & entry.occMask

			if blockers == 0 {
				break
			}
		}
	}

	return table
}

func ray(dir direction, sq square) bitboard {
	return rayTable[dir][sq]
}

func line(axis axis, sq square) bitboard {
	return lineTable[axis][sq]
}

func between(sq1 square, sq2 square) bitboard {
	return betweenTable[sq1][sq2]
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

func bishopAttacks(sq square, occupied bitboard) bitboard {
	offset := bishopMagicInfo[sq].offset
	occupied &= bishopMagicInfo[sq].occMask
	occupied *= bishopMagicInfo[sq].magic
	occupied >>= bishopMagicInfo[sq].shift

	return magicTable[offset+int(occupied)]
}

func rookAttacks(sq square, occupied bitboard) bitboard {
	offset := rookMagicInfo[sq].offset
	occupied &= rookMagicInfo[sq].occMask
	occupied *= rookMagicInfo[sq].magic
	occupied >>= rookMagicInfo[sq].shift

	return magicTable[offset+int(occupied)]
}

func queenAttacks(sq square, occupied bitboard) bitboard {
	return bishopAttacks(sq, occupied) | rookAttacks(sq, occupied)
}

func kingAttacks(sq square) bitboard {
	return kingAttackTable[sq]
}
