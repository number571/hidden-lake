package anon

import (
	anon_logger "github.com/number571/go-peer/pkg/anonymity/qb/logger"
)

func init() {
	// len(gLogMap)-1 => not used `0: ""`
	// int(CLogFinal)-2 => not used CLogFinal constants
	if len(gLogMap)-1 != int(CLogFinal)-2 {
		panic("len(log_map) != log_final")
	}
}

var gLogMap = map[anon_logger.ILogType]string{
	0: "", // invalid log

	// default (from go-peer)
	anon_logger.CLogBaseBroadcast:          "BRDCS",
	anon_logger.CLogBaseEnqueueRequest:     "ENQRQ",
	anon_logger.CLogBaseEnqueueResponse:    "ENQRS",
	anon_logger.CLogBaseGetResponse:        "GETRS",
	anon_logger.CLogInfoExist:              "EXIST",
	anon_logger.CLogInfoUndecryptable:      "UNDEC",
	anon_logger.CLogInfoWithoutResponse:    "WTHRS",
	anon_logger.CLogWarnMessageNull:        "MNULL",
	anon_logger.CLogWarnPayloadNull:        "PNULL",
	anon_logger.CLogWarnUnknownRoute:       "UNKRT",
	anon_logger.CLogWarnIncorrectResponse:  "ICRSP",
	anon_logger.CLogWarnIncorrectLayer1:    "ICLR1",
	anon_logger.CLogWarnQueueTasksOverflow: "QTOVF",
	anon_logger.CLogErroDatabaseGet:        "DBGET",
	anon_logger.CLogErroDatabaseSet:        "DBSET",

	// extend (from hidden lake)
	CLogBaseResponseModeFromService: "RSPMD",
	CLogBaseSendNetworkMessage:      "SNMSG",
	CLogBaseRecvNetworkMessage:      "RNMSG",
	CLogInfoResponseFromService:     "RSPSR",
	CLogInfoNoContent:               "NOCNT",
	CLogInfoHasOnlySubscribers:      "HONLS",
	CLogInfoNoConnections:           "NOCON",
	CLogWarnRequestToService:        "RQTSR",
	CLogWarnUndefinedService:        "UNDSR",
	CLogWarnInvalidRequestMethod:    "IRMTH",
	CLogWarnFailedReadFullBytes:     "RFBTS",
	CLogWarnAuthSubscriber:          "AUTHS",
	CLogWarnLimitOfSubscribers:      "LMSUB",
	CLogWarnMessageChanOverflow:     "MCOVR",
	CLogWarnTooManyRequests:         "TMREQ",
	CLogWarnConsumeLocked:           "CLOCK",
	CLogWarnNotInitialized:          "NINIT",
	CLogWarnInvalidMessageSize:      "INVMS",
	CLogErroLoadRequestType:         "LDRQT",
	CLogErroProxyRequestType:        "PXRQT",
	CLogErroInvalidMessageType:      "INVMT",
	CLogErroKeyNotFoundType:         "KEYNF",
}

const (
	// BASE
	CLogBaseResponseModeFromService anon_logger.ILogType = iota + anon_logger.CLogFinal + 1
	CLogBaseSendNetworkMessage
	CLogBaseRecvNetworkMessage

	// INFO
	CLogInfoResponseFromService
	CLogInfoNoContent
	CLogInfoHasOnlySubscribers
	CLogInfoNoConnections

	// WARN
	CLogWarnRequestToService
	CLogWarnUndefinedService
	CLogWarnInvalidRequestMethod
	CLogWarnFailedReadFullBytes
	CLogWarnAuthSubscriber
	CLogWarnLimitOfSubscribers
	CLogWarnMessageChanOverflow
	CLogWarnTooManyRequests
	CLogWarnConsumeLocked
	CLogWarnNotInitialized
	CLogWarnInvalidMessageSize

	// ERRO
	CLogErroLoadRequestType
	CLogErroProxyRequestType
	CLogErroInvalidMessageType
	CLogErroKeyNotFoundType

	// FINAL (not used in the map)
	CLogFinal
)
