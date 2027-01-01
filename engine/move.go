package engine

type flag uint16

const (
	quiteMove flag = iota
	doublePawnPush
	kingCastle
	queenCastle
	capture
	epCapture
	_
	_
	knightPromo
	bishopPromo
	rookPromo
	queenPromo
	knightPromoCapture
	bishopPromoCapture
	rookPromoCapture
	queenPromoCapture
)

type move uint16

func newMove(flag flag, from uint16, to uint16) move {
	return move(uint16((flag&0xF)<<11) | ((to & 0x3F) << 8) | (from & 0x3F))
}

func (m move) getFrom() uint16 {
	return uint16(m & 0x3F)
}

func (m move) getTo() uint16 {
	return uint16((m >> 6) & 0x3F)
}

func (m move) getFlag() flag {
	return flag((m >> 12) & 0x0F)
}
