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
		modifiedTokenTmpl, err := sjson.Set(tokenTmpl, kv[0], parseOverrideValue(kv[1]))
		if err != nil {
			return "", fmt.Errorf("failed to set value. key: %s, value: %s", kv[0], kv[1])
		}
		tokenTmpl = modifiedTokenTmpl
		slog.Debug("Set value", "key", kv[0], "value", kv[1])
	}
	return tokenTmpl, nil
}

// parseOverrideValue converts a "key=value" override's raw value into a
// typed Go value so sjson.Set serializes it as the matching JSON type.
// Without this, every override value is a Go string, so sjson.Set always
// quotes it (e.g. sfu.enabled=true would become the JSON string "true"
// instead of the boolean true), which fails to unmarshal into bool/int
// struct fields. Values that aren't a bool or number literal pass through
// unchanged as strings (e.g. scope.rooms.0.name=lesson-*).
func parseOverrideValue(raw string) interface{} {
	switch raw {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.Atoi(raw); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return f
	}
	return raw
}

// DeleteTokenTemplateKeys removes each JSON pointer path from tokenTmpl.
// Unlike ModifyTokenTemplate's overrides (which can only add or replace a
// value), this drops the key entirely — needed to remove a value baked into
// a template (e.g. DefaultTokenTemplateV3's maxSubscribersLimit) rather than
// just overriding it.
func DeleteTokenTemplateKeys(tokenTmpl string, paths []string) (string, error) {
	for _, p := range paths {
		modified, err := sjson.Delete(tokenTmpl, p)
		if err != nil {
			return "", fmt.Errorf("failed to delete key: %s", p)
		}
		tokenTmpl = modified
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

// VerifyToken checks HMAC signature and structural constraints of a SkyWay
// Auth Token. version ∈ {0,1,2} is treated as the v2-shaped payload
// (scope.app.id); version == 3 uses the flattened v3 shape (scope.appId,
// optional scope.rooms[]). Shared checks (jti UUIDv4, iat/exp seconds,
// exp ≤ iat+72h, total size ≤ 7KB) apply to both.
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

	if version != 0 && version != 1 && version != 2 && version != 3 {
		return fmt.Errorf("version should be undefined, 1, 2 or 3. value: %d", version)
	}

	if scope == nil {
		return fmt.Errorf("scope is required")
	}
	// scopeがオブジェクトでは無い場合はエラー
	scopeMap, ok := scope.(map[string]interface{})
	if !ok {
		return fmt.Errorf("scope should be object. value: %v", scope)
	}

	// v3 (scope.appId) と v2 (scope.app.id) で検証経路が分かれる
	if version == 3 {
		if err := verifyScopeV3(scopeMap); err != nil {
			return err
		}
	} else {
		if err := verifyScopeV2(scopeMap); err != nil {
			return err
		}
	}

	// tokenのサイズが7KBを超えている場合はエラー
	if len(tokenString) > 7*1024 {
		return fmt.Errorf("token size should be less than 7KB. size: %d", len(tokenString))
	}

	return nil
}

func verifyScopeV2(scopeMap map[string]interface{}) error {
	if _, ok := scopeMap["app"]; !ok {
		return fmt.Errorf("scope.app is required")
	}
	appMap, ok := scopeMap["app"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("scope.app should be object. value: %v", scopeMap["app"])
	}

	if _, ok := appMap["id"]; !ok {
		return fmt.Errorf("scope.app.id is required")
	}
	appIdStr, ok := appMap["id"].(string)
	if !ok {
		return fmt.Errorf("scope.app.id should be string. value: %v", appMap["id"])
	}
	parsed, err := uuid.Parse(appIdStr)
	if err != nil {
		return fmt.Errorf("scope.app.id should be UUID. value: %s", appIdStr)
	}
	if parsed.Version() != 4 {
		return fmt.Errorf("scope.app.id should be UUID v4. value: %s version: %d", appIdStr, parsed.Version())
	}
	return nil
}

func verifyScopeV3(scopeMap map[string]interface{}) error {
	if _, ok := scopeMap["appId"]; !ok {
		return fmt.Errorf("scope.appId is required")
	}
	appIdStr, ok := scopeMap["appId"].(string)
	if !ok {
		return fmt.Errorf("scope.appId should be string. value: %v", scopeMap["appId"])
	}
	parsed, err := uuid.Parse(appIdStr)
	if err != nil {
		return fmt.Errorf("scope.appId should be UUID. value: %s", appIdStr)
	}
	if parsed.Version() != 4 {
		return fmt.Errorf("scope.appId should be UUID v4. value: %s version: %d", appIdStr, parsed.Version())
	}

	// scope.rooms が存在するなら配列である必要がある
	if roomsRaw, ok := scopeMap["rooms"]; ok {
		rooms, isArr := roomsRaw.([]interface{})
		if !isArr {
			return fmt.Errorf("scope.rooms should be array. value: %v", roomsRaw)
		}
		for i, r := range rooms {
			room, isMap := r.(map[string]interface{})
			if !isMap {
				return fmt.Errorf("scope.rooms[%d] should be object. value: %v", i, r)
			}
			// member.sfu が存在するなら {enabled: bool, maxSubscribersLimit?: int}
			if memberRaw, hasMember := room["member"]; hasMember {
				member, isMemberMap := memberRaw.(map[string]interface{})
				if !isMemberMap {
					return fmt.Errorf("scope.rooms[%d].member should be object. value: %v", i, memberRaw)
				}
				if sfuRaw, hasSfu := member["sfu"]; hasSfu {
					sfu, isSfuMap := sfuRaw.(map[string]interface{})
					if !isSfuMap {
						return fmt.Errorf("scope.rooms[%d].member.sfu should be object. value: %v", i, sfuRaw)
					}
					if enabledRaw, hasEnabled := sfu["enabled"]; hasEnabled {
						if _, isBool := enabledRaw.(bool); !isBool {
							return fmt.Errorf("scope.rooms[%d].member.sfu.enabled should be bool. value: %v", i, enabledRaw)
						}
					}
					if maxRaw, hasMax := sfu["maxSubscribersLimit"]; hasMax {
						if _, isNum := maxRaw.(float64); !isNum {
							return fmt.Errorf("scope.rooms[%d].member.sfu.maxSubscribersLimit should be number. value: %v", i, maxRaw)
						}
					}
				}
			}
		}
	}
	return nil
}

// TokenGenerateInput is what `skyway-cli token` needs to issue a token.
type TokenGenerateInput struct {
	AppId        string
	SecretKey    string
	Expire       int
	Tmpl         string
	Version      int      // 2 = legacy, 3 = current default. Ignored for admin tokens.
	SetOverrides []string // "key=value" pairs applied to the template via sjson.
	IsAdmin      bool
}

// TokenGenerate issues a token and prints it. Dispatches to v2 or v3 based on
// in.Version; admin tokens bypass the version switch.
func TokenGenerate(ctx context.Context, in TokenGenerateInput, out io.Writer) error {
	if in.IsAdmin {
		s, err := GenerateAdminToken(in.AppId, in.SecretKey, in.Expire, in.SetOverrides)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, s)
		return err
	}

	var (
		s   string
		err error
	)
	// version は未指定 (0) の場合、v3 (最新) を既定にする
	version := in.Version
	if version == 0 {
		version = 3
	}

	switch version {
	case 3:
		s, err = GenerateTokenV3(in.Tmpl, in.AppId, in.SecretKey, in.Expire, in.SetOverrides)
	case 1, 2:
		if in.Tmpl == "" {
			return fmt.Errorf("token template (--tmpl or skyway.token.tmpl) is required for v%d", version)
		}
		s, err = GenerateToken(in.Tmpl, in.AppId, in.SecretKey, in.Expire, in.SetOverrides)
	default:
		return fmt.Errorf("unsupported token version: %d (supported: 2, 3)", version)
	}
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
	AppId        string
	SecretKey    string
	Expire       int
	Tmpl         string
	Version      int
	SetOverrides []string
	Port         int
}

// TokenServe starts an HTTP server that returns a freshly-issued token on
// GET /token. Blocks until the server stops. Dispatches on Version so a
// deployment can pin the v2 shape when its client SDKs still expect it.
func TokenServe(ctx context.Context, in TokenServeInput, out io.Writer) error {
	server := echo.New()
	server.HideBanner = true
	server.Use(middleware.Logger())

	server.GET("/token", func(c echo.Context) error {
		version := in.Version
		if version == 0 {
			version = 3
		}
		var (
			tokenString string
			err         error
		)
		switch version {
		case 3:
			tokenString, err = GenerateTokenV3(in.Tmpl, in.AppId, in.SecretKey, in.Expire, in.SetOverrides)
		default:
			tokenString, err = GenerateToken(in.Tmpl, in.AppId, in.SecretKey, in.Expire, in.SetOverrides)
		}
		if err != nil {
			return c.String(500, err.Error())
		}
		return c.String(200, tokenString)
	})
	return server.Start(":" + fmt.Sprint(in.Port))
}
