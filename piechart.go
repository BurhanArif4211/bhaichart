package bhaichart
import (
    tea "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
    "fmt"
	"strings"
)

// Slice represents one piece of the pie.
type Slice struct {
    Label string
    Value float64
    Color lipgloss.Color
}

// Model is the Bubble Tea model for a pie chart.
type Model struct {
    slices     []Slice
    width      int
    height     int
    showLegend bool
}

// UpdateSlicesMsg replaces the chart's slices entirely.
type UpdateSlicesMsg struct {
    Slices []Slice
}

// New creates a pie chart model.
func New(slices []Slice, opts ...Option) Model {
    m := Model{
        slices: slices,
        width:  40, // sensible default
        height: 10,
    }
    for _, opt := range opts {
        opt(&m)
    }
    return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        // Use 3/4 of terminal width, full height minus a margin
        m.width = msg.Width * 3 / 4
        m.height = msg.Height - 4
        if m.width < 20 {
            m.width = 20
        }
        if m.height < 6 {
            m.height = 6
        }
    case UpdateSlicesMsg:
        m.slices = msg.Slices
    }
    return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
    chart := renderPie(m.slices, m.width, m.height)
    if !m.showLegend || len(m.slices) == 0 {
        return chart
    }

    // Build legend
    var legend strings.Builder
    total := 0.0
    for _, s := range m.slices {
        total += s.Value
    }
    for _, s := range m.slices {
        pct := 0.0
        if total > 0 {
            pct = s.Value / total * 100
        }
        swatch := lipgloss.NewStyle().Foreground(s.Color).Render("●")
        legend.WriteString(swatch + " " + s.Label + " " + fmt.Sprintf("%.1f%%\n", pct))
    }

    return lipgloss.JoinHorizontal(lipgloss.Top,
        chart,
        lipgloss.NewStyle().PaddingLeft(2).Render(legend.String()),
    )
}
