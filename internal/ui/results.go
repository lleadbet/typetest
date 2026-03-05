package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/guptarohit/asciigraph"
)

// viewResults renders the results screen as a centered bordered panel.
// It shows WPM statistics followed by a line chart of WPM over time.
func (m Model) viewResults() string {
	if m.test == nil {
		return ""
	}

	w, h := m.termSize()

	header := m.styles.header.Render("Results")
	stats := m.renderStats()
	chartSection := m.renderChart()
	help := m.styles.dim.Render("enter: try again   q: quit")

	inner := strings.Join([]string{
		header,
		"",
		stats,
		"",
		chartSection,
		"",
		help,
	}, "\n")

	box := m.styles.panel.Render(inner)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

// renderStats displays the performance metrics (net WPM, raw WPM, error rate, and test duration)
func (m Model) renderStats() string {
	netWPM := m.test.NetWPM()
	rawWPM := m.test.RawWPM()
	errRate := m.test.ErrorRate()

	var duration time.Duration
	if !m.test.EndTime.IsZero() && !m.test.StartTime.IsZero() {
		duration = m.test.EndTime.Sub(m.test.StartTime).Round(time.Second)
	}

	label := m.styles.statLabel.Render
	value := m.styles.statValue.Render

	lines := []string{
		label("net WPM    ") + value(fmt.Sprintf("%.0f", netWPM)),
		label("raw WPM    ") + value(fmt.Sprintf("%.0f", rawWPM)),
		label("error rate ") + value(fmt.Sprintf("%.1f%%", errRate)),
		label("duration   ") + value(duration.String()),
	}
	return strings.Join(lines, "\n")
}

// renderChart draws an ASCII line chart of WPM sampled after each word
func (m Model) renderChart() string {
	data := m.test.WPMHistory()

	if len(data) < 2 {
		return m.styles.dim.Render("(not enough data for WPM chart)")
	}

	w, _ := m.termSize()

	// Leave room for the Y-axis labels (asciigraph adds them on the left) and
	// the panel padding. Cap at 80 columns for readability on wide terminals.
	chartWidth := w - 24
	if chartWidth < 20 {
		chartWidth = 20
	}
	if chartWidth > 80 {
		chartWidth = 80
	}

	graph := asciigraph.Plot(
		data,
		asciigraph.Height(8),
		asciigraph.Width(chartWidth),
		asciigraph.Caption("WPM over time"),
		asciigraph.Precision(0),
	)

	return m.styles.chart.Render(graph)
}
