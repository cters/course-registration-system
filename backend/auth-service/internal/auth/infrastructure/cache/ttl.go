package cache

import "time"

const (
	UserProfileCacheTTL         = 15 * time.Minute
	NegativeLoginCacheTTL       = 2 * time.Minute
)