package jwt

import (
	"errors"
	"time"

	"github.com/EspejelKevin/edumentor/src/internal/domain"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	Payload map[string]interface{} `json:"payload"`
	jwt.RegisteredClaims
}

type JWT struct {
	key        []byte
	duration   int
	timeFormat time.Duration
	service    string
}

func NewJWT(duration int, key, timeFormat, service string) *JWT {
	timeFormats := map[string]time.Duration{
		"seconds": time.Second,
		"minutes": time.Minute,
		"hour":    time.Hour,
	}
	return &JWT{[]byte(key), duration, timeFormats[timeFormat], service}
}

func (j *JWT) CreateToken(user *domain.User) (string, error) {
	payload := map[string]interface{}{
		"username":    user.UserName,
		"email":       user.Email,
		"name":        user.Name,
		"lastname":    user.LastName,
		"rol":         domain.IDRoles[user.RolID],
		"is_verified": user.Verified,
		"is_active":   user.Active,
		"phone":       user.Phone,
	}

	claims := Claims{
		payload,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.duration) * j.timeFormat)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.service,
			Subject:   user.Enrollment,
			ID:        uuid.NewString(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.key)
}

func (j *JWT) VerifyToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(j.key), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)

	if !ok {
		return nil, errors.New("unknown claims type, cannot proceed")
	}

	return claims, nil
}
