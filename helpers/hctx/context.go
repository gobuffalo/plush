package hctx

import (
	"context"
)

type Context interface {
	context.Context
	New() Context
	Has(key string) bool
	Update(key string, value any) bool
	Set(key string, value any)
}

type HelperContext interface {
	Context
	Block() (string, error)
	BlockWith(Context) (string, error)
	HasBlock() bool
	Render(s string) (string, error)
}
