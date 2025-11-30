package types

import "context"

type CunsumerI interface {
	Subscribe(ctx context.Context, subject string) error
}

