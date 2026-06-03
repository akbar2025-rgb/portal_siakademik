package middleware

import (
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

func init() {
	secret, _ := beego.AppConfig.String("jwt_secret")
	if secret == "" {
		secret = "pesantren-akademik-secret-key-2026"
	}
	jwtSecret = []byte(secret)
}

type Claims struct {
	UserId   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Nama     string `json:"nama"`
	RefId    int    `json:"ref_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userId int, username, role, nama string, refId int) (string, error) {
	claims := &Claims{
		UserId:   userId,
		Username: username,
		Role:     role,
		Nama:     nama,
		RefId:    refId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}

func JWTFilter(ctx *context.Context) {
	// Skip auth endpoints and static files
	path := ctx.Request.URL.Path
	if path == "/api/v1/auth/login" || !strings.HasPrefix(path, "/api/") {
		return
	}

	authHeader := ctx.Input.Header("Authorization")
	if authHeader == "" {
		ctx.Output.SetStatus(401)
		ctx.Output.JSON(map[string]interface{}{
			"success": false,
			"message": "Token tidak ditemukan",
		}, false, false)
		return
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := ValidateToken(tokenString)
	if err != nil {
		ctx.Output.SetStatus(401)
		ctx.Output.JSON(map[string]interface{}{
			"success": false,
			"message": "Token tidak valid",
		}, false, false)
		return
	}

	ctx.Input.SetData("userId", claims.UserId)
	ctx.Input.SetData("username", claims.Username)
	ctx.Input.SetData("role", claims.Role)
	ctx.Input.SetData("nama", claims.Nama)
	ctx.Input.SetData("refId", claims.RefId)
}
