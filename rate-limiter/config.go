package ratelimiter

type AlgoConfig interface {
	newLimiter() Limiter
}

type EndpointConfig struct {
	Endpoint string
	Algo     AlgoConfig 
}