package pldsize

import (
	"github.com/number571/go-peer/pkg/anonymity/qb"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	layer2 "github.com/number571/go-peer/pkg/crypto/scheme/layer2/symmetric"
)

const (
	CCryptoHeaderSize = (layer1.CMessageHeadSize + layer2.CMessageHeadSize + qb.CMessageHeadSize)
)

const (
	CStdPacketMinSize  = 200
	CStdPayloadMinSize = (CStdPacketMinSize - CCryptoHeaderSize)
)
