package traceid

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

type key struct{}

func New(ctx context.Context) context.Context {
	var id [16]byte
	rand.Read(id[:])
	return context.WithValue(ctx, key{}, hex.EncodeToString(id[:]))
}

func From(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}
