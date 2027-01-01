package engine

import (
	"fmt"
	"math/bits"
)

type square uint8

const (
	a1, b1, c1, d1, e1, f1, g1, h1 square = iota * 8, iota*8 + 1, iota*8 + 2, iota*8 + 3, iota*8 + 4, iota*8 + 5, iota*8 + 6, iota*8 + 7
	a2, b2, c2, d2, e2, f2, g2, h2
	a3, b3, c3, d3, e3, f3, g3, h3
	a4, b4, c4, d4, e4, f4, g4, h4
	a5, b5, c5, d5, e5, f5, g5, h5
	a6, b6, c6, d6, e6, f6, g6, h6
	a7, b7, c7, d7, e7, f7, g7, h7
	a8, b8, c8, d8, e8, f8, g8, h8
	squareCount square = iota * 8
)

/*
bitboards use little endian rank file mappings
  H  G  F  E  D  C  B  A
8 63 62 61 60 59 58 57 56
7 55 54 53 52 51 50 49 48
6 47 46 45 44 43 42 41 40
5 39 38 37 36 35 34 33 32
4 31 30 29 28 27 26 25 24
3 23 22 21 20 19 18 17 16
2 15 14 13 12 11 10  9  8
1  7  6  5  4  3  2  1  0
*/

type bitboard uint64

const (
	empty    bitboard = 0x0000000000000000
	universe bitboard = 0xFFFFFFFFFFFFFFFF

	rank1 bitboard = 0x00000000000000FF
	rank7 bitboard = 0x00FF000000000000
	rank8 bitboard = 0xFF00000000000000

	notRank1 bitboard = ^rank1
	notRank8 bitboard = ^rank8

	notAFile  bitboard = 0xFEFEFEFEFEFEFEFE
	notHFile  bitboard = 0x7F7F7F7F7F7F7F7F
	notABFile bitboard = 0xFCFCFCFCFCFCFCFC
	notGHFile bitboard = 0x3F3F3F3F3F3F3F3F

	aFile bitboard = ^notAFile
	hFile bitboard = ^notHFile
)

func printBitboard(b bitboard) {
	for rank := 7; rank >= 0; rank-- {
		for file := 0; file < 8; file++ {
			fmt.Printf("%d ", (b>>(rank*8+file))&1)
		}
		fmt.Println()
	}
}

func printlnBitboard(b bitboard) {
	printBitboard(b)
	fmt.Println()
}

func squareOf(b bitboard) square {
	return square(bits.TrailingZeros64(uint64(b)))
}

func bitboardOf(sq square) bitboard {
	return 1 << sq
}

func shiftN(b bitboard) bitboard {
	return b << 8
}

func shiftS(b bitboard) bitboard {
	return b >> 8
}

func shiftE(b bitboard) bitboard {
	return (b << 1) & notAFile
}

func shiftW(b bitboard) bitboard {
	return (b >> 1) & notHFile
}

func shiftNE(b bitboard) bitboard {
	return (b << 9) & notAFile
}

func shiftSE(b bitboard) bitboard {
	return (b >> 7) & notAFile
}

func shiftNW(b bitboard) bitboard {
	return (b << 7) & notHFile
}

func shiftSW(b bitboard) bitboard {
	return (b >> 9) & notHFile
}

func shiftNNE(b bitboard) bitboard {
	return (b << 17) & notAFile
}

func shiftNEE(b bitboard) bitboard {
	return (b << 10) & notABFile
}

func shiftNNW(b bitboard) bitboard {
	return (b << 15) & notHFile
}

func shiftNWW(b bitboard) bitboard {
	return (b << 6) & notGHFile
}

func shiftSSE(b bitboard) bitboard {
	return (b >> 15) & notAFile
}

func shiftSEE(b bitboard) bitboard {
	return (b >> 6) & notABFile
}

func shiftSSW(b bitboard) bitboard {
	return (b >> 17) & notHFile
}

func shiftSWW(b bitboard) bitboard {
	return (b >> 10) & notGHFile
}

type color uint8

const (
	white color = iota
	black
	sideCount
)

type pieceType uint8

const (
	pawns pieceType = iota
	knights
	bishops
	rooks
	queens
	king
	all
	invalid
	pieceTypeCount
)

type direction uint8

const (
	n direction = iota
	s
	e
	w
	ne
	se
	nw
	sw
	nne
	nee
	nnw
	nww
	sse
	see
	ssw
	sww
	directionCount
)

type axis uint8

const (
	rank axis = iota
	file
	diag
	antiDiag
	axisCount
)
