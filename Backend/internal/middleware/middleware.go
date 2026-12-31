package middleware

import (
	"net/http"
	"sync"
	"time"

	"filevault-backend/internal/apperr"
	"filevault-backend/internal/models"
	"filevault-backend/internal/services"

	"github.com/clerk/clerk-sdk-go/v2"
	clerkhttp "github.com/clerk/clerk-sdk-go/v2/http"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

const userKey = "user"

func User(c *gin.Context) *models.User {
	return c.MustGet(userKey).(*models.User)
}

// ClerkUserID verifies the session token and returns the user's id, or "" without a valid one.
// The SDK caches Clerk's signing keys, so verifying does not need a network call.
func ClerkUserID(r *http.Request) string {
	var id string
	ignore := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	clerkhttp.WithHeaderAuthorization(clerkhttp.AuthorizationFailureHandler(ignore))(
		http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			if claims, ok := clerk.SessionClaimsFromContext(r.Context()); ok {
				id = claims.Subject
			}
		})).ServeHTTP(nil, r)
	return id
}

func RequireUser(identify func(*http.Request) string, users *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := identify(c.Request)
		if id == "" {
			apperr.Abort(c, apperr.Unauthorized)
			return
		}
		user, err := users.GetOrCreate(c.Request.Context(), id)
		if err != nil {
			apperr.Abort(c, err)
			return
		}
		c.Set(userKey, user)
	}
}

func RequireAdmin(c *gin.Context) {
	if User(c).Role != models.RoleAdmin {
		apperr.Abort(c, apperr.Forbidden)
	}
}

// CORS allows any origin. Requests are authorized by a bearer token and never by a cookie, so
// another site gains nothing from calling the API.
func CORS(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", "*")
	if c.Request.Method == http.MethodOptions {
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header("Access-Control-Max-Age", "7200")
		c.AbortWithStatus(http.StatusNoContent)
	}
}

func LimitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
}

// RateLimit gives every signed-in user, or every address when nobody is signed in, a token bucket.
//
// shortcut: buckets live in memory, move them to Redis when more than one instance runs.
func RateLimit(perSecond float64, burst int) gin.HandlerFunc {
	type bucket struct {
		*rate.Limiter
		seen time.Time
	}
	var (
		mu      sync.Mutex
		buckets = map[string]*bucket{}
		swept   = time.Now()
		// An idle bucket is full again after this long, so forgetting it changes nothing.
		idle = time.Duration(float64(burst)/perSecond*float64(time.Second)) + time.Second
	)
	allow := func(key string) bool {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		if now.Sub(swept) > idle {
			for k, b := range buckets {
				if now.Sub(b.seen) > idle {
					delete(buckets, k)
				}
			}
			swept = now
		}
		b := buckets[key]
		if b == nil {
			b = &bucket{Limiter: rate.NewLimiter(rate.Limit(perSecond), burst)}
			buckets[key] = b
		}
		b.seen = now
		return b.AllowN(now, 1)
	}
	return func(c *gin.Context) {
		key := c.ClientIP()
		if user, ok := c.Get(userKey); ok {
			key = user.(*models.User).ID
		}
		if !allow(key) {
			c.Header("Retry-After", "1")
			apperr.Abort(c, apperr.RateLimited)
		}
	}
}
