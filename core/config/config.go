package config

import "time"

type AppConfig struct {
	RateLimiter RateLimiterConfig
	Redis       RedisConfig
	API         APIConfig
}

type APIConfig struct {
	Prefix string
}

type RedisConfig struct {
	Url string
}

type RateLimiterConfig struct {
	GlobalLimit   int64
	EndpointLimit int64
	UserLimit     int64
	IPLimit       int64
	Window        time.Duration
}
