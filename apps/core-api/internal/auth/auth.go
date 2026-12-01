package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleBuyer Role = "BUYER"
	RoleOwner Role = "OWNER"
	RoleAgent Role = "AGENT"
	RoleAdmin Role = "ADMIN"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleBuyer, RoleOwner, RoleAgent, RoleAdmin:
		return true
	default:
		return false
	}
}

type Principal struct {
	UserID    uuid.UUID
	RawUserID string
	Role      Role
}

type contextKey string

const principalKey contextKey = "auth_principal"

var (
	ErrUnauthenticated = errors.New("unauthenticated")
	ErrInvalidToken    = errors.New("invalid token")
)

var seededUserIDs = map[Role]uuid.UUID{
	RoleBuyer: uuid.MustParse("11111111-1111-1111-1111-111111111101"),
	RoleOwner: uuid.MustParse("11111111-1111-1111-1111-111111111102"),
	RoleAgent: uuid.MustParse("11111111-1111-1111-1111-111111111103"),
	RoleAdmin: uuid.MustParse("11111111-1111-1111-1111-111111111104"),
}

// ResolveUserUUID maps any user identifier string deterministically to a valid UUID.
func ResolveUserUUID(rawUserID string, role Role) uuid.UUID {
	trimmed := strings.TrimSpace(rawUserID)
	if trimmed == "" {
		if seeded, ok := seededUserIDs[role]; ok {
			return seeded
		}
		return seededUserIDs[RoleBuyer]
	}
	if parsed, err := uuid.Parse(trimmed); err == nil {
		return parsed
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("proptech-user:"+trimmed))
}

// AuthenticateRequest extracts Principal from Bearer token (e2e-token or HS256 JWT) or X-User-Role / X-User-Id headers.
func AuthenticateRequest(r *http.Request, jwtSecret string) (Principal, error) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if authHeader != "" {
		if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			return Principal{}, ErrInvalidToken
		}
		token := strings.TrimSpace(authHeader[7:])
		if token == "" {
			return Principal{}, ErrInvalidToken
		}
		if strings.HasPrefix(token, "e2e-token-") {
			return parseE2EToken(token)
		}
		return parseHS256JWT(token, jwtSecret)
	}

	roleHeader := strings.ToUpper(strings.TrimSpace(r.Header.Get("X-User-Role")))
	if roleHeader != "" {
		role := Role(roleHeader)
		if !role.IsValid() {
			return Principal{}, ErrInvalidToken
		}
		rawID := strings.TrimSpace(r.Header.Get("X-User-Id"))
		return Principal{
			UserID:    ResolveUserUUID(rawID, role),
			RawUserID: rawID,
			Role:      role,
		}, nil
	}

	return Principal{}, ErrUnauthenticated
}

func parseE2EToken(token string) (Principal, error) {
	// Format: e2e-token-{role}-{user_id} or e2e-token-{role}
	rest := strings.TrimPrefix(token, "e2e-token-")
	parts := strings.SplitN(rest, "-", 2)
	if len(parts) == 0 || parts[0] == "" {
		return Principal{}, ErrInvalidToken
	}
	role := Role(strings.ToUpper(parts[0]))
	if !role.IsValid() {
		return Principal{}, ErrInvalidToken
	}
	rawID := ""
	if len(parts) == 2 {
		rawID = strings.TrimSpace(parts[1])
	}
	return Principal{
		UserID:    ResolveUserUUID(rawID, role),
		RawUserID: rawID,
		Role:      role,
	}, nil
}

type jwtClaims struct {
	Sub    string `json:"sub"`
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

func parseHS256JWT(token, secret string) (Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Principal{}, ErrInvalidToken
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return Principal{}, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Principal{}, ErrInvalidToken
	}
	var claims jwtClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return Principal{}, ErrInvalidToken
	}
	if claims.Exp > 0 && time.Now().Unix() > claims.Exp {
		return Principal{}, ErrInvalidToken
	}
	role := Role(strings.ToUpper(strings.TrimSpace(claims.Role)))
	if !role.IsValid() {
		return Principal{}, ErrInvalidToken
	}
	rawID := claims.UserID
	if rawID == "" {
		rawID = claims.Sub
	}
	return Principal{
		UserID:    ResolveUserUUID(rawID, role),
		RawUserID: rawID,
		Role:      role,
	}, nil
}

// SignHS256JWT creates an HS256-signed JWT for testing and auth flows.
func SignHS256JWT(secret, userID string, role Role, ttl time.Duration) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	claims := jwtClaims{
		Sub:    userID,
		UserID: userID,
		Role:   string(role),
		Exp:    time.Now().Add(ttl).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig, nil
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

func HasRole(role Role, allowed ...Role) bool {
	for _, a := range allowed {
		if role == a {
			return true
		}
	}
	return false
}
