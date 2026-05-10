package ui

import (
	"context"
	"time"

	"github.com/maestro-milagro/Bubble-tea/internal/models"

	tea "charm.land/bubbletea/v2"
)

type statsMsg models.Stats

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

func (m Model) collectStats() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), m.Timeout)
		defer stop()
		stats, err := m.Collector.GetStats(ctx, m.DockerContainerID)
		if err != nil {
			return errMsg{err}
		}
		return statsMsg(stats)
	})
}
