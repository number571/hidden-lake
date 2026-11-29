package meshtastic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/storage/cache"

	_ "embed"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	hla_settings "github.com/number571/hidden-lake/internal/adapters/meshtastic/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
	"github.com/number571/hidden-lake/internal/utils/runner/script"
)

type sBinaryMessagePayload struct {
	FChannel uint8  `json:"channel"`
	FMessage []byte `json:"message"`
}

const (
	netMessageChanSize = 32
)

var (
	//go:embed service/script.py
	gScriptTemplate string
	//go:embed service/requirements.txt
	gRequirementsBody string
)

var (
	_ IMeshtasticAdapter = &sMeshtasticAdapter{}
)

type sMeshtasticAdapter struct {
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fCache        cache.ICache
	fScriptRunner script.IScriptRunner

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
	scriptRunner := script.NewScriptRunner(
		pSettings.GetDevPath(),
		gRequirementsBody,
		gScriptTemplate,
	)
	return &sMeshtasticAdapter{
		fSettings:   pSettings,
		fNetMsgChan: make(chan layer1.IMessage, netMessageChanSize),
		fCache:      pCache,
		fScriptRunner: scriptRunner.
			WithAddr(pSettings.GetAddress()).
			WithPath(pSettings.GetPath()).
			WithName(hla_settings.CAppShortName).
			WithCloser(closerFunc(scriptRunner)),
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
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

	go func() { _ = p.runSubscriber(ctx) }()

	if err := p.fScriptRunner.Run(ctx); err != nil {
		return errors.Join(ErrRunning, err)
	}

	return nil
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
		WithConn("meshtastic")

	if uint64(msgGotLen) != msgLen {
		p.fLogger.PushWarn(logBuilder.WithType(anon_logger.CLogWarnIncorrectLayer1))
		return ErrInvalidMessageSize
	}

	hash := encoding.HexEncode(pNetMsg.GetHash())
	_ = p.fCache.Set(hash, []byte{})

	delay := time.Duration(0)
	if maxDelay := p.fSettings.GetMaxDelayTime().Milliseconds(); maxDelay != 0 {
		v := random.NewRandom().GetUint64() % uint64(maxDelay) // nolint:gosec
		delay = time.Duration(v) * time.Millisecond            // nolint:gosec
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-pCtx.Done():
		return pCtx.Err()
	case <-timer.C:
	}

	httpClient := &http.Client{Timeout: p.fSettings.GetWriteTimeout()}
	_, _, err := api.Request(
		pCtx,
		httpClient,
		http.MethodPost,
		p.fScriptRunner.GetServiceAddr(),
		nil,
		&sBinaryMessagePayload{
			FChannel: p.fSettings.GetChannel(),
			FMessage: pNetMsg.GetBody(),
		},
	)
	if err != nil {
		p.fLogger.PushWarn(logBuilder)
		return err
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

func (p *sMeshtasticAdapter) runSubscriber(pCtx context.Context) error {
	msgSize := p.fSettings.GetAdapterSettings().GetMessageSizeBytes()

	ticker := time.NewTicker(p.fSettings.GetWatchPeriod())
	defer ticker.Stop()

	for {
		select {
		case <-pCtx.Done():
			return pCtx.Err()
		case <-ticker.C:
			serviceAddr := p.fScriptRunner.GetServiceAddr()

			logBuilder := anon_logger.NewLogBuilder(p.fShortName)
			logBuilder.WithConn(serviceAddr)

			if serviceAddr == "" {
				p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoConnections))
				continue
			}

			_, rsp, err := api.Request(
				pCtx,
				&http.Client{Timeout: p.fSettings.GetReadTimeout()},
				http.MethodGet,
				serviceAddr,
				nil,
				nil,
			)
			if err != nil {
				p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogBaseRecvNetworkMessage))
				continue
			}

			var msgs []*sBinaryMessagePayload
			if err := json.Unmarshal(rsp, &msgs); err != nil {
				p.fLogger.PushWarn(logBuilder.WithType(anon_logger.CLogWarnMessageNull))
				continue
			}

			for _, v := range msgs {
				switch {
				case v.FChannel != p.fSettings.GetChannel():
					continue
				case uint64(len(v.FMessage)) != msgSize:
					continue
				}

				msg := layer1.NewMessage(
					layer1.NewConstructSettings(&layer1.SConstructSettings{
						FSettings: p.fSettings.GetAdapterSettings(),
					}),
					v.FMessage,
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

func closerFunc(pScriptRunner script.IScriptRunner) func() error {
	return func() error {
		serviceAddr := pScriptRunner.GetServiceAddr()
		if serviceAddr == "" {
			return nil
		}
		_, _, err := api.Request(
			context.Background(),
			&http.Client{Timeout: 5 * time.Second},
			http.MethodDelete,
			serviceAddr,
			nil,
			nil,
		)
		return err
	}
}
