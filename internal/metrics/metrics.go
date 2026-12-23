// SPDX-License-Identifier: Elastic-2.0

// Package metrics holds the counters of the domain.
package metrics

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Metrics counts deliveries, changes of alerts and messages.
type Metrics struct {
	deliveries, changes, messages metric.Int64Counter
}

// New makes the counters and sets every series known at start to 0.
func New(ctx context.Context, provider metric.MeterProvider) (*Metrics, error) {
	meter := provider.Meter("github.com/ostendorf-cloud/alert-board")
	m := &Metrics{}
	var err error
	if m.deliveries, err = meter.Int64Counter("alertboard.deliveries",
		metric.WithDescription("Deliveries of sources."), metric.WithUnit("{delivery}")); err != nil {
		return nil, fmt.Errorf("counter of deliveries: %w", err)
	}
	if m.changes, err = meter.Int64Counter("alertboard.alert.changes",
		metric.WithDescription("Episodes of alerts that opened or ended."), metric.WithUnit("{change}")); err != nil {
		return nil, fmt.Errorf("counter of changes: %w", err)
	}
	if m.messages, err = meter.Int64Counter("alertboard.messages",
		metric.WithDescription("Tries to send a message."), metric.WithUnit("{message}")); err != nil {
		return nil, fmt.Errorf("counter of messages: %w", err)
	}
	for _, kind := range []string{"alertmanager", "uptime_kuma"} {
		for _, result := range []string{"stored", "invalid", "refused", "failed"} {
			m.deliveries.Add(ctx, 0, metric.WithAttributes(attribute.String("source_kind", kind), attribute.String("result", result)))
		}
	}
	m.Changes(ctx, map[string]int{"opened": 0, "resolved": 0, "manual": 0, "stale": 0, "removed": 0})
	m.Messages(ctx, 0, 0, 0)
	return m, nil
}

// Delivery counts one delivery.
func (m *Metrics) Delivery(ctx context.Context, kind, result string) {
	m.deliveries.Add(ctx, 1, metric.WithAttributes(attribute.String("source_kind", kind), attribute.String("result", result)))
}

// Changes counts episodes by how they changed.
func (m *Metrics) Changes(ctx context.Context, changed map[string]int) {
	for change, n := range changed {
		m.changes.Add(ctx, int64(n), metric.WithAttributes(attribute.String("change", change)))
	}
}

// Messages counts the results of one round of sending.
func (m *Metrics) Messages(ctx context.Context, sent, retried, failed int) {
	for result, n := range map[string]int{"sent": sent, "retried": retried, "failed": failed} {
		m.messages.Add(ctx, int64(n), metric.WithAttributes(attribute.String("result", result)))
	}
}
