package script

import "context"

type IScriptRunner interface {
	Run(context.Context) error
	GetServiceAddr() string

	WithPath(string) IScriptRunner
	WithName(string) IScriptRunner
	WithAddr(string) IScriptRunner
	WithCloser(func() error) IScriptRunner
}
