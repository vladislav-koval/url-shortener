package requestid

import (
	"context"
	"regexp"

	"github.com/google/uuid"
)

const LogKey = "request_id"

type requestIDContextKey struct{}

var (
	key requestIDContextKey

	validRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
)

func New() string {
	return uuid.NewString()
}

func IsValid(id string) bool {
	return validRe.MatchString(id)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key, id)
}

func FromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(key).(string)

	return id, ok
}
