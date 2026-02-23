package kafka

import (
	"context"
	"sync"
)

type Publisher interface {
	Publish(ctx context.Context, topic string, envelope Envelope) error
	Published(topic string) []Envelope
}

type MemoryPublisher struct {
	mu      sync.RWMutex
	records map[string][]Envelope
}

func NewMemoryPublisher() *MemoryPublisher {
	return &MemoryPublisher{records: make(map[string][]Envelope)}
}

func (p *MemoryPublisher) Publish(_ context.Context, topic string, envelope Envelope) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.records[topic] = append(p.records[topic], envelope)
	return nil
}

func (p *MemoryPublisher) Published(topic string) []Envelope {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return append([]Envelope(nil), p.records[topic]...)
}
