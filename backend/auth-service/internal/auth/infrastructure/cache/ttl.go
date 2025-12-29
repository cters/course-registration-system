package cache

import "time"

const (
	UserProfileCacheTTL         = 15 * time.Minute
	UserLoginInfoCacheTTL       = 15 * time.Minute
	StudentEnrollmentFactsTTL   = 60 * time.Minute
)