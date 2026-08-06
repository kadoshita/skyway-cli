package actions

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/tidwall/sjson"
)

// SkyWayAdminAuthToken is the JWT payload for an Admin Auth Token (Room /
// Recording API bearer). It has no scope; every admin action is allowed.
type SkyWayAdminAuthToken struct {
	Jti           string `json:"jti"`
	Iat           int    `json:"iat"`
	Exp           int    `json:"exp"`
	AppId         string `json:"appId"`
	jwt.MapClaims `json:"-"`
}

// SkyWayAuthToken is the v2-shaped Auth Token distributed to clients.
type SkyWayAuthToken struct {
	Jti           string               `json:"jti"`
	Iat           int                  `json:"iat"`
	Exp           int                  `json:"exp"`
	Version       int                  `json:"version"`
	Scope         SkyWayAuthTokenScope `json:"scope"`
	jwt.MapClaims `json:"-"`
}
type SkyWayAuthTokenScope struct {
	App SkyWayAuthTokenAppScope `json:"app"`
}
type SkyWayAuthTokenAppScope struct {
	Id        string                        `json:"id"`
	Actions   []string                      `json:"actions"`
	Turn      bool                          `json:"turn"`
	Analytics bool                          `json:"analytics"`
	Channels  []SkyWayAuthTokenChannelScope `json:"channels"`
}
type SkyWayAuthTokenChannelScope struct {
	Id      string                       `json:"id"`
	Name    string                       `json:"name"`
	Actions []string                     `json:"actions"`
	Members []SkyWayAuthTokenMemberScope `json:"members"`
	SfuBots []SkyWayAuthTokenSfuBotScope `json:"sfuBots"`
}
type SkyWayAuthTokenMemberScope struct {
	Id           string                           `json:"id"`
	Name         string                           `json:"name"`
	Actions      []string                         `json:"actions"`
	Publication  SkyWayAuthTokenPublicationScope  `json:"publication"`
	Subscription SkyWayAuthTokenSubscriptionScope `json:"subscription"`
}
type SkyWayAuthTokenPublicationScope struct {
	Actions []string `json:"actions"`
}
type SkyWayAuthTokenSubscriptionScope struct {
	Actions []string `json:"actions"`
}
type SkyWayAuthTokenSfuBotScope struct {
	Actions     []string                         `json:"actions"`
	Forwardings []SkyWayAuthTokenForwardingScope `json:"forwardings"`
}
type SkyWayAuthTokenForwardingScope struct {
	Actions []string `json:"actions"`
}

// ModifyTokenTemplate applies each "key=value" pair as an sjson.Set on the
// token template JSON. It is safe to pass an empty slice — the template is
// returned unchanged.
func ModifyTokenTemplate(tokenTmpl string, values []string) (string, error) {
	for _, v := range values {
		kv := strings.Split(v, "=")
		if len(kv) != 2 {
			return "", fmt.Errorf("invalid value: %s", v)
		}
		modifiedTokenTmpl, err := sjson.Set(tokenTmpl, kv[0], kv[1])
		if err != nil {
			return "", fmt.Errorf("failed to set value. key: %s, value: %s", kv[0], kv[1])
		}
		tokenTmpl = modifiedTokenTmpl
		slog.Debug("Set value", "key", kv[0], "value", kv[1])
	}
	return tokenTmpl, nil
}

// GenerateToken issues an HS256-signed v2 Auth Token from tokenTmpl.
// jti / iat / exp / scope.app.id are always overwritten with fresh values.
func GenerateToken(tokenTmpl string, appId string, secretKey string, expire int, values []string) (string, error) {
	var token SkyWayAuthToken

	modifiedTokenTmpl, err := ModifyTokenTemplate(tokenTmpl, values)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(modifiedTokenTmpl), &token); err != nil {
		return "", fmt.Errorf("invalid token template. skyway.token.tmpl: %s", tokenTmpl)
	}

	// jti, iat, exp and appId are overwrited by command line arguments
	token.Jti = uuid.New().String()
	token.Iat = int(time.Now().Unix())
	token.Exp = int(time.Now().Add(time.Duration(expire) * time.Second).Unix())
	token.Scope.App.Id = appId

	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, token).SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to generate token. err: %v", err)
	}
	return tokenString, nil
}

// GenerateAdminToken issues an HS256-signed Admin Auth Token.
// Values in the form "key=value" may override jti/iat/exp/appId.
func GenerateAdminToken(appId string, secretKey string, expire int, values []string) (string, error) {
	var token SkyWayAdminAuthToken
	token.Jti = uuid.New().String()
	token.Iat = int(time.Now().Unix())
	token.Exp = int(time.Now().Add(time.Duration(expire) * time.Second).Unix())
	token.AppId = appId

	for _, v := range values {
		kv := strings.Split(v, "=")
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "jti":
			token.Jti = kv[1]
		case "iat":
			var err error
			token.Iat, err = strconv.Atoi(kv[1])
			if err != nil {
				return "", fmt.Errorf("failed to convert iat. iat: %s", kv[1])
			}
		case "exp":
			var err error
			token.Exp, err = strconv.Atoi(kv[1])
			if err != nil {
				return "", fmt.Errorf("failed to convert exp. exp: %s", kv[1])
			}
		case "appId":
			token.AppId = kv[1]
		}
	}

	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, token).SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to generate token. err: %v", err)
	}
	return tokenString, nil
}

// DecodeAdminToken parses the token WITHOUT verifying its HMAC signature.
// Only for `token decode --admin` — always use VerifyToken when trust matters.
func DecodeAdminToken(token string) (SkyWayAdminAuthToken, error) {
	var decoded SkyWayAdminAuthToken
	_, err := jwt.ParseWithClaims(token, &decoded, func(t *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})

	return decoded, err
}

// DecodeToken parses the v2-shaped token WITHOUT verifying its signature.
func DecodeToken(token string) (SkyWayAuthToken, error) {
	var decoded SkyWayAuthToken
	_, err := jwt.ParseWithClaims(token, &decoded, func(t *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})
	return decoded, err
}

// VerifyToken checks HMAC signature and structural constraints of a v2 Auth
// Token (jti UUIDv4, iat/exp seconds, exp ≤ iat+72h, scope.app.id UUIDv4,
// total size ≤ 7KB, version ∈ {0,1,2}).
func VerifyToken(tokenString string, secretKey string) error {
	var decoded = jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(tokenString, decoded, func(t *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if err != nil {
		return err
	}

	var jti string
	var iat int64
	var exp int64
	var version int
	var scope interface{}
	for key, value := range decoded {
		if key == "jti" {
			jti = value.(string)
		}
		if key == "iat" {
			iat = int64(value.(float64))
		}
		if key == "exp" {
			exp = int64(value.(float64))
		}
		if key == "scope" {
			scope = value
		}
		if key == "version" {
			version = int(value.(float64))
		}
	}

	if jti == "" {
		return fmt.Errorf("jti is required")
	}
	parsed, err := uuid.Parse(jti)
	if err != nil {
		return fmt.Errorf("jti should be UUID. value: %s", jti)
	}
	if parsed.Version() != 4 {
		return fmt.Errorf("jti should be UUID v4. value: %s version: %d", jti, parsed.Version())
	}

	if iat == 0 {
		return fmt.Errorf("iat is required")
	}
	// 秒単位のunixタイムスタンプの桁数は10桁なので、iatが10桁ではない場合はエラー
	if len(strconv.FormatInt(iat, 10)) != 10 {
		return fmt.Errorf("iat should be seconds unix timestamp. value: %d", iat)
	}
	// iatが現在時刻の2分後よりも後の場合はエラー
	if iat > (int64(time.Now().Add(2 * time.Minute).Unix())) {
		return fmt.Errorf("iat should be less than 2 minutes from now. value: %d", iat)
	}

	if exp == 0 {
		return fmt.Errorf("exp is required")
	}
	// 秒単位のunixタイムスタンプの桁数は10桁なので、expが10桁ではない場合はエラー
	if len(strconv.FormatInt(exp, 10)) != 10 {
		return fmt.Errorf("exp should be seconds unix timestamp. value: %d", exp)
	}
	// expがiatから72時間を超えている場合はエラー
	if exp > (iat + 60*60*72) {
		return fmt.Errorf("exp should be less than 72 hours from iat. iat: %d exp: %d", iat, exp)
	}

	if version != 0 && version != 1 && version != 2 {
		return fmt.Errorf("version should be undefined, 1 or 2. value: %d", version)
	}

	if scope == nil {
		return fmt.Errorf("scope is required")
	}
	// scopeがオブジェクトでは無い場合はエラー
	if _, ok := scope.(map[string]interface{}); !ok {
		return fmt.Errorf("scope should be object. value: %v", scope)
	}

	scopeMap := scope.(map[string]interface{})
	if _, ok := scopeMap["app"]; !ok {
		return fmt.Errorf("scope.app is required")
	}
	// scope.appがオブジェクトでは無い場合はエラー
	if _, ok := scopeMap["app"].(map[string]interface{}); !ok {
		return fmt.Errorf("scope.app should be object. value: %v", scopeMap["app"])
	}

	appMap := scopeMap["app"].(map[string]interface{})
	if _, ok := appMap["id"]; !ok {
		return fmt.Errorf("scope.app.id is required")
	}
	// scope.app.idがUUID v4形式ではない場合はエラー
	appId := appMap["id"].(string)
	parsed, err = uuid.Parse(appId)
	if err != nil {
		return fmt.Errorf("scope.app.id should be UUID. value: %s", appId)
	}
	if parsed.Version() != 4 {
		return fmt.Errorf("scope.app.id should be UUID v4. value: %s version: %d", appId, parsed.Version())
	}

	// tokenのサイズが7KBを超えている場合はエラー
	if len(tokenString) > 7*1024 {
		return fmt.Errorf("token size should be less than 7KB. size: %d", len(tokenString))
	}

	return nil
}

// TokenGenerateInput is what `skyway-cli token` needs to issue a token.
type TokenGenerateInput struct {
	AppId     string
	SecretKey string
	Expire    int
	Tmpl      string
	IsAdmin   bool
}

// TokenGenerate issues a token and prints it, matching the existing
// `token`/`token --admin` behavior.
func TokenGenerate(ctx context.Context, in TokenGenerateInput, out io.Writer) error {
	if in.IsAdmin {
		s, err := GenerateAdminToken(in.AppId, in.SecretKey, in.Expire, []string{})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, s)
		return err
	}
	s, err := GenerateToken(in.Tmpl, in.AppId, in.SecretKey, in.Expire, []string{})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, s)
	return err
}

// TokenVerifyInput is what `skyway-cli token verify` consumes.
type TokenVerifyInput struct {
	SecretKey string
	In        io.Reader
}

// TokenVerify reads a token from in.In (line-terminated, matching stdin
// behavior), verifies it, and prints "Token is valid" on success.
func TokenVerify(ctx context.Context, in TokenVerifyInput, out io.Writer) error {
	reader := bufio.NewReader(in.In)
	tokenBytes, err := reader.ReadBytes('\n')
	if err != nil {
		return err
	}
	if err := VerifyToken(string(tokenBytes), in.SecretKey); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "Token is valid")
	return err
}

// TokenDecodeInput is what `skyway-cli token decode` consumes.
type TokenDecodeInput struct {
	IsAdmin bool
	Pretty  bool
	In      io.Reader
}

// TokenDecode parses a token (without verifying its signature) and prints
// the claim payload as JSON. Admin/regular is selected by IsAdmin.
func TokenDecode(ctx context.Context, in TokenDecodeInput, out io.Writer) error {
	reader := bufio.NewReader(in.In)
	tokenBytes, err := reader.ReadBytes('\n')
	if err != nil {
		return err
	}

	if in.IsAdmin {
		decoded, err := DecodeAdminToken(string(tokenBytes))
		// Errors are ignored because the token is only decoded, not verified.
		if err != nil && !errors.Is(err, jwt.ErrSignatureInvalid) {
			return err
		}
		return WriteJSON(out, decoded, in.Pretty)
	}

	decoded, err := DecodeToken(string(tokenBytes))
	if err != nil && !errors.Is(err, jwt.ErrSignatureInvalid) {
		return err
	}
	return WriteJSON(out, decoded, in.Pretty)
}

// TokenServeInput drives `skyway-cli token serve`.
type TokenServeInput struct {
	AppId     string
	SecretKey string
	Expire    int
	Tmpl      string
	Port      int
}

// TokenServe starts an HTTP server that returns a freshly-issued token on
// GET /token. Blocks until the server stops.
func TokenServe(ctx context.Context, in TokenServeInput, out io.Writer) error {
	server := echo.New()
	server.HideBanner = true
	server.Use(middleware.Logger())

	server.GET("/token", func(c echo.Context) error {
		tokenString, err := GenerateToken(in.Tmpl, in.AppId, in.SecretKey, in.Expire, []string{})
		if err != nil {
			return c.String(500, err.Error())
		}
		return c.String(200, tokenString)
	})
	return server.Start(":" + fmt.Sprint(in.Port))
}
