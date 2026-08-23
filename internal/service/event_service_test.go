package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"testing"
)

func TestEventBusDelivery(t *testing.T) {
	b := NewEventBus()
	defer b.Close()
	ch := b.Subscribe(domain.EventBookingCreated)
	if e := b.Publish(context.Background(), domain.Event{ID: "e", Type: domain.EventBookingCreated}); e != nil {
		t.Fatal(e)
	}
	select {
	case e := <-ch:
		if e.ID != "e" {
			t.Fatal(e)
		}
	case <-context.Background().Done():
		t.Fatal("no event")
	}
	if len(b.Events(domain.EventBookingCreated)) != 1 {
		t.Fatal("event history")
	}
}
func TestEventBusCancellation(t *testing.T) {
	b := NewEventBus()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := b.Publish(ctx, domain.Event{Type: domain.EventPaymentCaptured}); e == nil {
		t.Fatal("cancel ignored")
	}
	b.Close()
}
