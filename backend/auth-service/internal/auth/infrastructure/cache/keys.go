package cache

const (
	UserProfileCacheKeyPattern      = "auth:user:profile:%d"
	UserSessionCacheKeyPattern      = "auth:session:%d"
	StudentEnrollmentFactsCacheKey  = "auth:student:facts:%s"
	NegativeLoginCacheKeyPattern    = "auth:user:neg_login:%s"
)