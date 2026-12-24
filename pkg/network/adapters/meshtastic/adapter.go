package meshtastic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"

	_ "embed"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
)

const (
	netMessageChanSize = 256
)

var (
	_ IMeshtasticAdapter = &sMeshtasticAdapter{}
)

type sMeshtasticAdapter struct {
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fCache       cache.ICache
	fSerialRadio *serialRadio
	fChannel     uint8

	fShortName string
	fLogger    logger.ILogger
}

func NewMeshtasticAdapter(
	pSettings ISettings,
	pCache cache.ICache,
) IMeshtasticAdapter {
	adapterSettings := pSettings.GetAdapterSettings()
	switch {
	case adapterSettings.GetMessageSizeBytes() > CLimitMessageSizeBytes:
		panic("message_size_bytes > 200")
	case adapterSettings.GetWorkSizeBits() != 0:
		panic("work_size_bits != 0")
	}
	logger := logger.NewLogger(
		logger.NewSettings(&logger.SSettings{}),
		func(_ logger.ILogArg) string { return "" },
	)
	splited := strings.Split(pSettings.GetConnection(), "@")
	devPath := splited[0]
	channel := 0
	if len(splited) > 1 {
		channel, _ = strconv.Atoi(splited[1])
	}
	return &sMeshtasticAdapter{
		fSettings:    pSettings,
		fNetMsgChan:  make(chan layer1.IMessage, netMessageChanSize),
		fSerialRadio: &serialRadio{devPath: devPath},
		fCache:       pCache,
		fChannel:     uint8(channel), //nolint:gosec
		fLogger:      logger,
	}
}

func (p *sMeshtasticAdapter) WithLogger(pName string, pLogger logger.ILogger) IMeshtasticAdapter {
	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sMeshtasticAdapter) Run(pCtx context.Context) error {
	ctx, cancel := context.WithCancel(pCtx)
	defer cancel()

	if err := p.runSerialListener(ctx); err != nil {
		return err
	}

	return ctx.Err()
}

func (p *sMeshtasticAdapter) Produce(pCtx context.Context, pNetMsg layer1.IMessage) error {
	msgLen := p.fSettings.GetAdapterSettings().GetMessageSizeBytes() + layer1.CMessageHeadSize
	msgGotLen := len(pNetMsg.ToBytes())

	logBuilder := anon_logger.NewLogBuilder(p.fShortName)
	logBuilder.
		WithType(internal_anon_logger.CLogBaseSendNetworkMessage).
		WithHash(pNetMsg.GetHash()).
		WithProof(pNetMsg.GetProof()).
		WithSize(msgGotLen).
		WithConn(settings.CAppAdapterName)

	if uint64(msgGotLen) != msgLen {
		p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidMessageSize))
		return ErrInvalidMessageSize
	}

	// adapter can redirect received message
	hash := encoding.HexEncode(pNetMsg.GetHash())
	_ = p.fCache.Set(hash, []byte{})

	delay := time.Duration(0)
	if maxDelay := p.fSettings.GetMaxDelayTime().Milliseconds(); maxDelay != 0 {
		v := random.NewRandom().GetUint64() % uint64(maxDelay) //nolint:gosec
		delay = time.Duration(v) * time.Millisecond            //nolint:gosec
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-pCtx.Done():
		return pCtx.Err()
	case <-timer.C:
	}

	if err := p.fSerialRadio.send(p.fChannel, pNetMsg.GetBody()); err != nil {
		p.fLogger.PushWarn(logBuilder)
		return ErrBroadcastMessage
	}

	p.fLogger.PushInfo(logBuilder)
	return nil
}

func (p *sMeshtasticAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	select {
	case <-pCtx.Done():
		return nil, pCtx.Err()
	case msg := <-p.fNetMsgChan:
		return msg, nil
	}
}

func (p *sMeshtasticAdapter) runSerialListener(pCtx context.Context) error {
	msgSize := p.fSettings.GetAdapterSettings().GetMessageSizeBytes()

	ctx, cancel := context.WithCancel(pCtx)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		_ = p.fSerialRadio.close() // break reader
	}()

	defer func() {
		cancel()
		<-done
	}()

	for {
		if err := pCtx.Err(); err != nil {
			return err
		}

		logBuilder := anon_logger.NewLogBuilder(p.fShortName)
		logBuilder.WithConn(p.fSerialRadio.devPath)

		pldBytes, err := p.fSerialRadio.read(p.fChannel)
		if err != nil {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnNotInitialized))
			_ = p.fSerialRadio.reopen(pCtx, time.Minute)
			continue
		}
		if uint64(len(pldBytes)) != msgSize {
			continue
		}

		msg := layer1.NewMessage(
			layer1.NewConstructSettings(&layer1.SConstructSettings{
				FSettings: p.fSettings.GetAdapterSettings(),
			}),
			pldBytes,
		)

		logBuilder.
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(len(msg.ToBytes()))

		hash := encoding.HexEncode(msg.GetHash())
		if ok := p.fCache.Set(hash, []byte{}); !ok {
			p.fLogger.PushInfo(logBuilder.WithType(anon_logger.CLogInfoExist))
			continue
		}

		if ok := p.pushMessageToChan(msg); !ok {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnMessageChanOverflow))
			continue
		}

		p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))
	}
}

func (p *sMeshtasticAdapter) pushMessageToChan(pMsg layer1.IMessage) bool {
	select {
	case p.fNetMsgChan <- pMsg:
		return true
	default:
		return false
	}
}
