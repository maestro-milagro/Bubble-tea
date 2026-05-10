package ui

import (
	"awesomeProject2/internal/collector"
	"awesomeProject2/internal/models"
	"time"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	Collector         collector.UsageCollector
	stats             models.Stats
	error             error
	Timeout           time.Duration
	DockerContainerID string
}

func (m Model) Init() tea.Cmd {
	return m.collectStats()
}
