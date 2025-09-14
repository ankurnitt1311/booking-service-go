package redislock

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type Locker struct {
	Rdb *redis.Client
}

func (l *Locker) TryLockSeats(ctx context.Context, showID string, seatIDs []string) (bool, error) {
	script := `
        for i, seat in ipairs(ARGV) do
            if redis.call("EXISTS", KEYS[1] .. ":" .. seat) == 1 then
                return 0
            end
        end
        for i, seat in ipairs(ARGV) do
            redis.call("SET", KEYS[1] .. ":" .. seat, "locked", "EX", 30)
        end
        return 1
    `
	result, err := l.Rdb.Eval(ctx, script, []string{showID}, seatIDs).Result()
	if err != nil {
		return false, err
	}
	return result.(int64) == 1, nil
}
