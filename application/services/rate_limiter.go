package services

import (
	"context"
	"time"

	"github.com/DuduAlmeida/dudu.web.go.redis-rate-limiter/driven/cache"
)

type RateLimiterService struct {
	cache cache.Cache
}

func NewRateLimiterService(cache cache.Cache) *RateLimiterService {
	return &RateLimiterService{
		cache,
	}
}

type LimitResult struct {
	Allowed   bool
	Remaining int64
}

func (s *RateLimiterService) CheckLimit(ctx context.Context, key string, limit int64, window time.Duration) (LimitResult, error) {
	count, err := s.cache.Increment(ctx, key)
	if err != nil {
		return LimitResult{}, err
	}

	if count == 1 {
		s.cache.ExpiresIn(ctx, key, window)
	}

	if count > limit {
		return LimitResult{Allowed: false, Remaining: 0}, nil
	}

	return LimitResult{Allowed: true, Remaining: limit - count}, nil
}

func (s *RateLimiterService) CheckTokenBucket(ctx context.Context, key string, capacity int64, refillRate float64) (LimitResult, error) {
	now := time.Now().Unix()

	res, err := s.cache.ExecuteScript(ctx, s.tokenBucketScriptInLua(), []string{key}, capacity, refillRate, now)
	if err != nil {
		return LimitResult{}, err
	}

	// O Redis retorna um array: [allowed, remaining]
	result := res.([]interface{})
	allowed := result[0].(int64) == 1
	remaining := result[1].(int64)

	return LimitResult{
		Allowed:   allowed,
		Remaining: remaining,
	}, nil
}

func (s *RateLimiterService) tokenBucketScriptInLua() string {
	return `
	-- KEYS[1]: A chave do rate limit (ex: rl:user_1)
	-- ARGV[1]: Capacidade máxima do bucket
	-- ARGV[2]: Taxa de preenchimento (tokens por segundo)
	-- ARGV[3]: Timestamp atual (em segundos)

	local bucket = redis.call('HMGET', KEYS[1], 'tokens', 'last_updated')
	local capacity = tonumber(ARGV[1])
	local refill_rate = tonumber(ARGV[2])
	local now = tonumber(ARGV[3])

	local tokens
	local last_updated

	if bucket[1] == false then
			-- Primeira vez: balde começa cheio
			tokens = capacity
			last_updated = now
	else
			tokens = tonumber(bucket[1])
			last_updated = tonumber(bucket[2])
			
			-- Calcula quanto tempo passou e adiciona tokens
			local delta = math.max(0, now - last_updated)
			local refill = delta * refill_rate
			tokens = math.min(capacity, tokens + refill)
			last_updated = now
	end

	local allowed = 0
	if tokens >= 1 then
			tokens = tokens - 1
			allowed = 1
	end

	redis.call('HMSET', KEYS[1], 'tokens', tokens, 'last_updated', last_updated)
	-- Expira a chave após 5 minutos de inatividade para limpar o banco
	redis.call('EXPIRE', KEYS[1], 300)

	return {allowed, math.floor(tokens)}
`
}
