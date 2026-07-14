package bhaichart
type Option func(*Model)

func WithLegend() Option {
    return func(m *Model) {
        m.showLegend = true
    }
}

func WithSize(w, h int) Option {
    return func(m *Model) {
        m.width = w
        m.height = h
    }
}

// WithSize returns a copy of the model with the given dimensions.
func (m Model) WithSize(w, h int) Model {
	m.width = w
	m.height = h
	return m
}
