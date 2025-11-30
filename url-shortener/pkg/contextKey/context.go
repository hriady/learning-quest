package contextkey

import (
	"context"
	"strconv"
)

type ContextKey string

const (
	UserIDContextKey = ContextKey("user_id")
)

func GetUserIDFromContext(ctx context.Context) (int64, bool) {
	value, ok := ctx.Value(UserIDContextKey).(string)
	if !ok || value == "" {
		return 0, false
	}

	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false
	}

	return id, true
}
