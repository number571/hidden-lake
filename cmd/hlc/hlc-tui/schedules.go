package main

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type filesharerPollTickMsg struct{}

func scheduleFilesharerPoll() tea.Cmd {
	return tea.Tick(filesharerPollInterval, func(time.Time) tea.Msg {
		return filesharerPollTickMsg{}
	})
}

type friendsPingTickMsg struct{}

func scheduleFriendsPing() tea.Cmd {
	return tea.Tick(friendPingInterval, func(time.Time) tea.Msg {
		return friendsPingTickMsg{}
	})
}

func scheduleServicesPing(services []hlServiceItem) tea.Cmd {
	snapshot := make([]hlServiceItem, len(services))
	copy(snapshot, services)
	return tea.Tick(servicePingInterval, func(time.Time) tea.Msg {
		return cmdPingServices(snapshot)()
	})
}

func scheduleRealtimeListen(m *model, alias string, delay time.Duration) tea.Cmd {
	if m.listenCancel != nil {
		m.listenCancel()
		m.listenCancel = nil
	}
	m.listenGen++
	gen := m.listenGen
	ctx, cancel := context.WithCancel(context.Background())
	m.listenCancel = cancel

	return tea.Tick(delay, func(time.Time) tea.Msg {
		if ctx.Err() != nil {
			return publisherRealtimeMsg{gen: gen, err: ctx.Err()}
		}
		return cmdListenMessage(ctx, gen, alias)()
	})
}
