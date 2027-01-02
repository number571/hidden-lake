package config

import (
	logger "github.com/number571/hidden-lake/internal/utils/logger/std"
)

type IConfig interface {
	GetSettings() IConfigSettings
	GetLogging() logger.ILogging
	GetAddress() IAddress
	GetConnection() uint16
}

type IConfigSettings interface {
	GetRetryNum() uint64
	GetPageOffset() uint64
	GetPagesLimit() uint64
}

type IAddress interface {
	GetInternal() uint16
	GetExternal() uint16
}
