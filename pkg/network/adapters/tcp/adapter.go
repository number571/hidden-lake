package tcp

import (
	"context"
	"errors"
	"sync"

	"github.com/number571/go-peer/pkg/logger"
	"github.com/number571/go-peer/pkg/network"
	"github.com/number571/go-peer/pkg/network/conn"
	"github.com/number571/go-peer/pkg/network/connkeeper"
	"github.com/number571/go-peer/pkg/storage/cache"

	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/hidden-lake/internal/adapters/tcp/pkg/settings"
	internal_anon_logger "github.com/number571/hidden-lake/internal/utils/logger/anon"
)

const (
	netMessageChanSize = 256
)

var (
	_ ITCPAdapter = &sTCPAdapter{}
)

type sTCPAdapter struct {
	fSettings   ISettings
	fNetMsgChan chan layer1.IMessage

	fConnKeeper connkeeper.IConnKeeper

	fShortName string
	fLogger    logger.ILogger
}

func NewTCPAdapter(
	pSettings ISettings,
	pCache cache.ICache,
	pConnsGetter func() []string,
) ITCPAdapter {
	adapterSettings := pSettings.GetAdapterSettings()
	p := &sTCPAdapter{
		fSettings:   pSettings,
		fNetMsgChan: make(chan layer1.IMessage, netMessageChanSize),
		fLogger: logger.NewLogger(
			logger.NewSettings(&logger.SSettings{}),
			func(_ logger.ILogArg) string { return "" },
		),
	}
	p.fConnKeeper = connkeeper.NewConnKeeper(
		connkeeper.NewSettings(&connkeeper.SSettings{
			FDuration:    pSettings.GetConnKeepPeriod(),
			FConnections: pConnsGetter,
		}),
		network.NewNode(
			network.NewSettings(&network.SSettings{
				FAddress:      pSettings.GetAddress(),
				FMaxConnects:  pSettings.GetConnNumLimit(),
				FReadTimeout:  pSettings.GetRecvTimeout(),
				FWriteTimeout: pSettings.GetSendTimeout(),
				FConnSettings: conn.NewSettings(&conn.SSettings{
					FMessageSettings:       adapterSettings,
					FLimitMessageSizeBytes: adapterSettings.GetMessageSizeBytes(),
					FWaitReadTimeout:       pSettings.GetWaitTimeout(),
					FDialTimeout:           pSettings.GetDialTimeout(),
					FReadTimeout:           pSettings.GetRecvTimeout(),
					FWriteTimeout:          pSettings.GetSendTimeout(),
				}),
			}),
			p.handlerFunc(),
			pCache,
		),
	)
	return p
}

func (p *sTCPAdapter) handlerFunc() network.IHandlerF {
	return func(_ context.Context, _ network.INode, conn conn.IConn, msg layer1.IMessage) error {
		adapterSettings := p.fSettings.GetAdapterSettings()

		msgLen := adapterSettings.GetMessageSizeBytes() + layer1.CMessageHeadSize
		msgGotLen := len(msg.ToBytes())

		logBuilder := anon_logger.NewLogBuilder(p.fShortName).
			WithType(internal_anon_logger.CLogBaseRecvNetworkMessage).
			WithHash(msg.GetHash()).
			WithProof(msg.GetProof()).
			WithSize(msgGotLen).
			WithConn(conn.GetSocket().RemoteAddr().String())

		if uint64(msgGotLen) != msgLen {
			p.fLogger.PushWarn(logBuilder.WithType(internal_anon_logger.CLogWarnInvalidMessageSize))
			return ErrInvalidMessageSize
		}

		p.fLogger.PushInfo(logBuilder)
		p.fNetMsgChan <- msg
		return nil
	}
}

func (p *sTCPAdapter) WithLogger(pName string, pLogger logger.ILogger) ITCPAdapter {
	p.fShortName = pName
	p.fLogger = pLogger
	return p
}

func (p *sTCPAdapter) GetConnKeeper() connkeeper.IConnKeeper {
	return p.fConnKeeper
}

func (p *sTCPAdapter) Run(pCtx context.Context) error {
	chCtx, cancel := context.WithCancel(pCtx)
	defer cancel()

	const N = 2

	errs := make([]error, N)
	wg := &sync.WaitGroup{}
	wg.Add(N)

	go func() {
		defer func() { wg.Done(); cancel() }()
		errs[0] = p.fConnKeeper.GetNetworkNode().Run(chCtx)
	}()

	go func() {
		defer func() { wg.Done(); cancel() }()
		errs[1] = p.fConnKeeper.Run(chCtx)
	}()

	wg.Wait()

	select {
	case <-pCtx.Done():
		return pCtx.Err()
	default:
		errs := append([]error{ErrRunning}, errs...)
		return errors.Join(errs...)
	}
}

func (p *sTCPAdapter) Produce(pCtx context.Context, pNetMsg layer1.IMessage) error {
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

	networkNode := p.fConnKeeper.GetNetworkNode()
	if err := networkNode.BroadcastMessage(pCtx, pNetMsg); err != nil {
		if errors.Is(err, network.ErrNoConnections) {
			p.fLogger.PushInfo(logBuilder.WithType(internal_anon_logger.CLogInfoNoConnections))
		} else {
			p.fLogger.PushWarn(logBuilder)
		}
		return errors.Join(ErrBroadcast, err)
	}
	p.fLogger.PushInfo(logBuilder)
	return nil
}

func (p *sTCPAdapter) Consume(pCtx context.Context) (layer1.IMessage, error) {
	select {
	case <-pCtx.Done():
		return nil, pCtx.Err()
	case msg := <-p.fNetMsgChan:
		return msg, nil
	}
}
