package server

import (
	"context"
	"testing"

	"github.com/alexedwards/scs/v2"
	"github.com/stretchr/testify/assert"
)

func TestAdjustCheckoutLineProductQty(t *testing.T) {
	t.Parallel()

	sm := scs.New()
	ctx, err := sm.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	productID := "prod-1"
	if _, err := AddToCheckoutLineProductIDs(ctx, sm, productID, 1); err != nil {
		t.Fatal(err)
	}

	if err := AdjustCheckoutLineProductQty(ctx, sm, productID, 1); err != nil {
		t.Fatal(err)
	}
	ids, _ := sm.Get(ctx, skCheckoutLineProductIDs).([]string)
	assert.Len(t, ids, 2)

	if err := AdjustCheckoutLineProductQty(ctx, sm, productID, -1); err != nil {
		t.Fatal(err)
	}
	ids, _ = sm.Get(ctx, skCheckoutLineProductIDs).([]string)
	assert.Len(t, ids, 1)
}

func TestCountCartLineUnits(t *testing.T) {
	t.Parallel()

	sm := scs.New()
	ctx, err := sm.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, 0, CountCartLineUnits(ctx, sm))

	if _, err := AddToCheckoutLineProductIDs(ctx, sm, "a", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := AddToCheckoutLineProductIDs(ctx, sm, "b", 1); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, 3, CountCartLineUnits(ctx, sm))
	assert.Equal(t, 2, CountUniqueCartProducts(ctx, sm))
}