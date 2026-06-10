package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"ai-cloud/config"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(userID uint, username, role string) (string, error) {
	claims := JWTClaims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.AppConfig.JWT.ExpireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.AppConfig.JWT.Secret))
}

func ParseToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.AppConfig.JWT.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}

func GeneratePID() string {
	const charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	pid := "PID-"
	for i := 0; i < 16; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		pid += string(charset[n.Int64()])
	}
	return pid
}

func GenerateOrderNo() string {
	now := time.Now()
	prefix := now.Format("20060102150405")
	randPart := make([]byte, 6)
	charset := "0123456789"
	for i := range randPart {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		randPart[i] = charset[n.Int64()]
	}
	return fmt.Sprintf("PAY%s%s", prefix, string(randPart))
}

func GenerateAPIKey() string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	key := "zz-"
	for i := 0; i < 32; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		key += string(charset[n.Int64()])
	}
	return key
}

func RandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	value := ""
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		value += string(charset[n.Int64()])
	}
	return value
}

func GenerateDomainAuthCode(pid, apiKey, domain string) string {
	domain = NormalizeDomain(domain)
	payload := pid + "|" + domain
	mac := hmac.New(sha256.New, []byte(apiKey))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func NormalizeDomain(domain string) string {
	domain = strings.TrimSpace(strings.ToLower(domain))
	domain = strings.TrimPrefix(domain, "http://")
	domain = strings.TrimPrefix(domain, "https://")
	domain = strings.TrimSuffix(domain, "/")
	if i := strings.Index(domain, "/"); i >= 0 {
		domain = domain[:i]
	}
	if strings.HasPrefix(domain, "[") {
		if i := strings.LastIndex(domain, "]"); i >= 0 {
			return strings.Trim(domain[:i+1], "[]")
		}
	}
	if i := strings.LastIndex(domain, ":"); i > 0 {
		domain = domain[:i]
	}
	return domain
}

func GenerateLicenseToken(pid, domain string, expiresAt int64) string {
	payload := fmt.Sprintf("%s|%s|%d", pid, domain, expiresAt)
	mac := hmac.New(sha256.New, []byte(config.AppConfig.JWT.Secret))
	mac.Write([]byte(payload))
	return payload + "|" + hex.EncodeToString(mac.Sum(nil))
}

func VerifyLicenseToken(token, pid, domain string) bool {
	parts := strings.Split(token, "|")
	if len(parts) != 4 || parts[0] != pid || parts[1] != domain {
		return false
	}
	expiresAt, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || time.Now().Unix() > expiresAt {
		return false
	}
	expected := GenerateLicenseToken(parts[0], parts[1], expiresAt)
	return hmac.Equal([]byte(token), []byte(expected))
}

func MaskSecret(secret string) string {
	if secret == "" {
		return ""
	}
	runes := []rune(secret)
	if len(runes) <= 8 {
		return "****"
	}
	return string(runes[:4]) + "****" + string(runes[len(runes)-4:])
}

func Response(code int, msg string, data interface{}) map[string]interface{} {
	return map[string]interface{}{
		"code": code,
		"msg":  msg,
		"data": data,
	}
}

func PageResponse(code int, msg string, data interface{}, total int64) map[string]interface{} {
	return map[string]interface{}{
		"code":  code,
		"msg":   msg,
		"data":  data,
		"total": total,
	}
}
