// Package ratelimit implementa janelas fixas de tentativas no Redis.
package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct{ RDB *redis.Client }

// INCR e PEXPIRE juntos: sem isso, uma queda entre os dois deixaria a chave eterna.
var hit = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return n`)

// Allow registra uma tentativa e diz se ela está dentro do limite.
func (l *Limiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	n, err := hit.Run(ctx, l.RDB, []string{"rl:" + key}, window.Milliseconds()).Int()
	return n <= limit, err
}

func (l *Limiter) Reset(ctx context.Context, key string) {
	l.RDB.Del(ctx, "rl:"+key)
}
