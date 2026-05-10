package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/lipgloss"
)

var monitorStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#7D56F4")).
	Padding(1).
	MarginTop(1)

var barStyle = lipgloss.NewStyle().
	Blink(true).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#006400")).
	PaddingLeft(1).
	PaddingRight(1)

var mainDockerBarStyle = lipgloss.NewStyle().
	Blink(true).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#FFA500")).
	PaddingLeft(1).
	PaddingRight(1)

var dockerBarStyle = lipgloss.NewStyle().
	Blink(true).
	PaddingLeft(1).
	Foreground(lipgloss.Color("#FAFAFA")).
	Background(lipgloss.Color("#006400")).
	PaddingLeft(1).
	PaddingRight(1)

var n = "\n"

func (m Model) View() tea.View {

	if m.error != nil {
		return tea.NewView(fmt.Sprintf("\nWe had some trouble: %v\n\n", m.error))
	}
	s := monitorStyle.Render("MONITORING")
	s += n + n
	s += barStyle.Render(fmt.Sprintf("Использование CPU: %.2f%%", m.stats.CPUUsage))
	s += n
	s += barStyle.Render(fmt.Sprintf("Использование RAM: %v", m.stats.MemUsage))
	s += n + n
	s += mainDockerBarStyle.Render("DOCKER")
	s += n
	s += dockerBarStyle.Render(fmt.Sprintf("Docker CPU: %v", m.stats.DockerStats.DockerCPU))
	s += n
	s += dockerBarStyle.Render(fmt.Sprintf("Docker Mem: %v", m.stats.DockerStats.DockerMem))
	s += n

	return tea.NewView("\n" + s + "\n\n")
}
