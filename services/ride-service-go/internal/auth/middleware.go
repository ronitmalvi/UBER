package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	apperrors "github.com/ronitmalvi/UBER/ride-service-go/internal/errors"
)

const (
	identityKey = "auth.identity"
	actorKey    = "auth.actor"
)

// Actor is who is calling, in ride-service terms. Exactly one field is set.
type Actor struct {
	RiderID  uint // user ID of a rider
	DriverID uint // drivers.id of a driver (not the user ID)
}

// DriverLookup maps a driver user to their driver profile ID.
type DriverLookup interface {
	DriverIDForUser(userID uint) (uint, error)
}

func abort(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"success": false, "error": message})
}

// Authenticate requires a valid "Authorization: Bearer <token>" header.
func Authenticate(v *Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
			abort(c, http.StatusUnauthorized, "missing bearer token")
			return
		}

		identity, err := v.Verify(strings.TrimSpace(token))
		if err != nil {
			abort(c, http.StatusUnauthorized, err.Error())
			return
		}

		c.Set(identityKey, identity)
		c.Next()
	}
}

// RequireRole allows only the given roles. Use after Authenticate.
func RequireRole(roles ...Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity := IdentityFrom(c)
		for _, r := range roles {
			if identity != nil && identity.Role == r {
				c.Next()
				return
			}
		}
		abort(c, http.StatusForbidden, "this action is not allowed for your role")
	}
}

// ResolveActor turns the identity into an Actor. Drivers must have created
// their driver profile first. Use after Authenticate.
func ResolveActor(lookup DriverLookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		identity := IdentityFrom(c)
		if identity == nil {
			abort(c, http.StatusUnauthorized, "not authenticated")
			return
		}

		actor := Actor{}

		switch identity.Role {
		case RoleRider:
			actor.RiderID = identity.UserID
		case RoleDriver:
			driverID, err := lookup.DriverIDForUser(identity.UserID)
			if errors.Is(err, apperrors.ErrNotFound) {
				abort(c, http.StatusForbidden, "create your driver profile first (POST /drivers)")
				return
			}
			if err != nil {
				abort(c, http.StatusInternalServerError, "could not load driver profile")
				return
			}
			actor.DriverID = driverID
		}

		c.Set(actorKey, actor)
		c.Next()
	}
}

func IdentityFrom(c *gin.Context) *Identity {
	value, ok := c.Get(identityKey)
	if !ok {
		return nil
	}
	identity, _ := value.(*Identity)
	return identity
}

func ActorFrom(c *gin.Context) Actor {
	value, _ := c.Get(actorKey)
	actor, _ := value.(Actor)
	return actor
}
