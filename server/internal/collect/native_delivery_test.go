package collect

import (
	"errors"
	"testing"
	"time"

	"github.com/githubnext/gh-cao/server/internal/collectnative"
	"github.com/githubnext/gh-cao/server/internal/operational/memory"
)

func TestReserveNativeDeliveryRequiresDeduplicator(t *testing.T) {
	_, _, err := Queue{}.reserveNativeDelivery(t.Context(), "provider:delivery")
	if !errors.Is(err, collectnative.ErrUnsupported) {
		t.Fatalf("missing deduplicator error = %v", err)
	}
}

func TestReserveNativeDeliveryLifecycle(t *testing.T) {
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	queue := Queue{Deliveries: store.OperationalServices().Deliveries}
	ctx := t.Context()

	release, duplicate, err := queue.reserveNativeDelivery(ctx, "provider:delivery")
	if err != nil || duplicate || release == nil {
		t.Fatalf("first reservation: release=%t duplicate=%t err=%v", release != nil, duplicate, err)
	}
	if _, _, err := queue.reserveNativeDelivery(ctx, "provider:delivery"); !errors.Is(err, ErrDeliveryInProgress) {
		t.Fatalf("concurrent reservation error = %v", err)
	}

	release()
	release, duplicate, err = queue.reserveNativeDelivery(ctx, "provider:delivery")
	if err != nil || duplicate || release == nil {
		t.Fatalf("reservation after release: release=%t duplicate=%t err=%v", release != nil, duplicate, err)
	}
	release()

	if fresh, err := queue.Deliveries.RememberDelivery(ctx, "provider:delivery", time.Hour); err != nil || !fresh {
		t.Fatalf("remember delivery: fresh=%t err=%v", fresh, err)
	}
	release, duplicate, err = queue.reserveNativeDelivery(ctx, "provider:delivery")
	if err != nil || !duplicate || release != nil {
		t.Fatalf("committed delivery: release=%t duplicate=%t err=%v", release != nil, duplicate, err)
	}
}

func TestReserveNativeDeliveryRejectsInvalidID(t *testing.T) {
	store, err := memory.New(memory.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	queue := Queue{Deliveries: store.OperationalServices().Deliveries}
	release, duplicate, err := queue.reserveNativeDelivery(t.Context(), "")
	if err == nil || duplicate || release != nil {
		t.Fatalf("empty delivery: release=%t duplicate=%t err=%v", release != nil, duplicate, err)
	}
}
