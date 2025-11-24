package auth

import (
	"crypto/rsa"
	"errors"
	"net/http"
	"strings"
	"task/crypto"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v3/jwk"
)

var (
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	Jwk        jwk.Key
)

type Claims struct {
	UserId string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func InitKeys() error {
	pemBytes, err := crypto.GenerateRSAPrivateKeyPEMBytes(4096)
	if err != nil {
		return err
	}

	privateKey, err = jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
	if err != nil {
		return err
	}

	publicKeyBytes, err := crypto.ExtractRSAPublicFromKeyPEM(pemBytes)
	if err != nil {
		return err
	}
	publicKey, err = jwt.ParseRSAPublicKeyFromPEM(publicKeyBytes)

	Jwk, _ = crypto.PublicKeyPEMToJWK(publicKeyBytes, "")

	return err
}

func GetJwtClaims(r *http.Request) (jwt.MapClaims, error) {
	auth := r.Header.Get("Authorization")
	parts := strings.SplitN(auth, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil, errors.New("invalid authorization header")
	}

	tokenStr := parts[1]
	token, err := jwt.Parse(
		tokenStr,
		func(t *jwt.Token) (interface{}, error) {
			return publicKey, nil
		},
		jwt.WithValidMethods([]string{"RS256"}),
	)

	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func IssueJwt(userId, role string) (string, error) {
	claims := Claims{
		userId,
		role,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	ss, err := token.SignedString(privateKey)

	return ss, err
}
