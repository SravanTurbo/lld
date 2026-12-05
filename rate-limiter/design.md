Problem:

design a rate limiter that can save api from abuse or ddos

Questions:

1. how are rate limits applied for an api?
    via configuration which is at api level
2. what does the configuration contain?
    algorithm and its required params 
3. can we assume config is loaded at the start and no dynamic updates to config at runtime?
    yes
4. what if config is missing for an api?
    fallback to default rate limits
5. how do we identify the user?
    userID, x-api-key or IP from request params of an API
6. should we maintain state for every id of the user? 
    we can assume we have one id at the end, and what the id will be based on what info we have of them, eg: userID > x-api-key > IP
7. what happens when quota is reached? what should be the response?
    block access with 429, and a retry-after time
8. what algorithms should we support?
    start with fixed-window
9. should we handle concurrency?
    yes 


Requirements:

1. configuration is loaded at the startup
2. configuration is api-level, contains: algorithm (fixedWindow, slidingWindow, token-bucket), algo-specific params (capacity, window, refillRatePerSecond etc)
3. input contains user identification userId and api endpoint
4. rate limits are applied at api level
5. fallback to default rate limits for missing config apis
6. response contains {allowed: true/false, retry-after: timestamp, remaining: int}
7. concurrency should be handled


Out of scope:

- dynamic loading of config
- metics and monitoring


Entities:

- EndpointConfig 
- RateLimiter //orchestrator
- Limiter (interface) which will be implemented by different algorithm limiters


Class-Design:

Class EndpointConfig:
    - endpoint: string
    - algorithm: RateLimitingAlgorithm
    - params: json

Class FixedWindowRateLimiter:
    - capcaity: int
    - window: time.duration
    - counters: map[string]FWCounter

Class FWCounter:
    - count: int
    - windowStart: time.Time

Class TokenBucketRateLimiter:
    - capacity: int
    - refillRatePerSecond: int
    - counters: map[string]TBCounter

class TBCounter:
    - count: int
    - lastRefillAt: time.Time

class RateLimter:
    - limiters: map[api]*Limiter
    - defaultLimiter: *Limiter 

interface Limiter:
    + allow(userId, endpoint) bool

class LimiterFactory:
    + createLimiter(config) *Limiter

enum RateLimitingAlgorithm - FIXED_WINDOW, SLIDING_WINDOW, TOKEN_BUCKET

