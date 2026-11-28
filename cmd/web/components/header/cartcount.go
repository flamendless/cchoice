package header

import "context"

type cartLineCountKey struct{}

func WithCartLineCount(ctx context.Context, count int) context.Context {
	return context.WithValue(ctx, cartLineCountKey{}, count)
}

func CartLineCount(ctx context.Context) int {
	if v := ctx.Value(cartLineCountKey{}); v != nil {
		if n, ok := v.(int); ok {
			return n
		}
	}
	return 0
}