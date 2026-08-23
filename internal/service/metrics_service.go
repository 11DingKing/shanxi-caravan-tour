package service

import (
	"context"
	"sort"
	"sync"
	"time"
)

type MetricPoint struct {
	Name   string
	Value  float64
	Labels map[string]string
	At     time.Time
}
type Metrics struct {
	mu     sync.RWMutex
	points []MetricPoint
}

func NewMetrics() *Metrics { return &Metrics{points: []MetricPoint{}} }
func (m *Metrics) Add(name string, value float64, labels map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	copyLabels := map[string]string{}
	for k, v := range labels {
		copyLabels[k] = v
	}
	m.points = append(m.points, MetricPoint{Name: name, Value: value, Labels: copyLabels, At: time.Now()})
}
func (m *Metrics) Inc(name string)                    { m.Add(name, 1, nil) }
func (m *Metrics) Dec(name string)                    { m.Add(name, -1, nil) }
func (m *Metrics) Observe(name string, value float64) { m.Add(name, value, nil) }
func (m *Metrics) Snapshot() []MetricPoint {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]MetricPoint, len(m.points))
	copy(out, m.points)
	for i := range out {
		out[i].Labels = map[string]string{}
		for k, v := range m.points[i].Labels {
			out[i].Labels[k] = v
		}
	}
	return out
}
func (m *Metrics) Since(at time.Time) []MetricPoint {
	return m.Filter(func(p MetricPoint) bool { return !p.At.Before(at) })
}
func (m *Metrics) Filter(fn func(MetricPoint) bool) []MetricPoint {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []MetricPoint{}
	for _, p := range m.points {
		if fn(p) {
			out = append(out, p)
		}
	}
	return out
}
func (m *Metrics) Values(name string) []float64 {
	xs := m.Filter(func(p MetricPoint) bool { return p.Name == name })
	out := make([]float64, 0, len(xs))
	for _, p := range xs {
		out = append(out, p.Value)
	}
	return out
}
func (m *Metrics) Sum(name string) float64 {
	total := 0.0
	for _, v := range m.Values(name) {
		total += v
	}
	return total
}
func (m *Metrics) Count(name string) int { return len(m.Values(name)) }
func (m *Metrics) Last(name string) (MetricPoint, bool) {
	xs := m.Filter(func(p MetricPoint) bool { return p.Name == name })
	if len(xs) == 0 {
		return MetricPoint{}, false
	}
	return xs[len(xs)-1], true
}
func (m *Metrics) Average(name string) float64 {
	xs := m.Values(name)
	if len(xs) == 0 {
		return 0
	}
	return m.Sum(name) / float64(len(xs))
}
func (m *Metrics) Min(name string) float64 {
	xs := m.Values(name)
	if len(xs) == 0 {
		return 0
	}
	sort.Float64s(xs)
	return xs[0]
}
func (m *Metrics) Max(name string) float64 {
	xs := m.Values(name)
	if len(xs) == 0 {
		return 0
	}
	sort.Float64s(xs)
	return xs[len(xs)-1]
}
func (m *Metrics) Names() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	seen := map[string]bool{}
	out := []string{}
	for _, p := range m.points {
		if !seen[p.Name] {
			seen[p.Name] = true
			out = append(out, p.Name)
		}
	}
	sort.Strings(out)
	return out
}
func (m *Metrics) Clear()   { m.mu.Lock(); defer m.mu.Unlock(); m.points = []MetricPoint{} }
func (m *Metrics) Len() int { m.mu.RLock(); defer m.mu.RUnlock(); return len(m.points) }
func (m *Metrics) Export(ctx context.Context) []MetricPoint {
	select {
	case <-ctx.Done():
		return nil
	default:
		return m.Snapshot()
	}
}
func (m *Metrics) Merge(other []MetricPoint) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.points = append(m.points, other...)
}
func (m *Metrics) GroupByName() map[string][]MetricPoint {
	out := map[string][]MetricPoint{}
	for _, p := range m.Snapshot() {
		out[p.Name] = append(out[p.Name], p)
	}
	return out
}
func (m *Metrics) GroupSum() map[string]float64 {
	out := map[string]float64{}
	for _, p := range m.Snapshot() {
		out[p.Name] += p.Value
	}
	return out
}
func (m *Metrics) LabelValues(name, label string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, p := range m.Snapshot() {
		if p.Name == name {
			if v, ok := p.Labels[label]; ok && !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
	sort.Strings(out)
	return out
}
