package actions

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// SkyWayAuthTokenV3 is the JWT payload for the v3 SkyWay Auth Token.
// Compared to v2 the scope tree is flattened: scope.appId replaces
// scope.app.id, and per-service toggles (turn/analytics/stt/noiseCancelling)
// live at scope root instead of scope.app.
type SkyWayAuthTokenV3 struct {
	Jti           string                 `json:"jti"`
	Iat           int                    `json:"iat"`
	Exp           int                    `json:"exp"`
	Version       int                    `json:"version"`
	Scope         SkyWayAuthTokenV3Scope `json:"scope"`
	jwt.MapClaims `json:"-"`
}

type SkyWayAuthTokenV3Scope struct {
	AppId           string                     `json:"appId"`
	Turn            *ToggleScope               `json:"turn,omitempty"`
	Analytics       *ToggleScope               `json:"analytics,omitempty"`
	Stt             *ToggleScope               `json:"stt,omitempty"`
	NoiseCancelling *ToggleScope               `json:"noiseCancelling,omitempty"`
	Rooms           []SkyWayAuthTokenV3Room    `json:"rooms,omitempty"`
}

// ToggleScope is the SkyWay {enabled: bool} wrapper used by scope-root
// service toggles (turn/analytics/stt/noiseCancelling).
type ToggleScope struct {
	Enabled bool `json:"enabled"`
}

type SkyWayAuthTokenV3Room struct {
	Id      string                    `json:"id,omitempty"`
	Name    string                    `json:"name,omitempty"`
	Methods []string                  `json:"methods,omitempty"`
	Sfu     *SkyWayAuthTokenV3Sfu     `json:"sfu,omitempty"`
	Member  *SkyWayAuthTokenV3Member  `json:"member,omitempty"`
}

type SkyWayAuthTokenV3Sfu struct {
	Enabled bool `json:"enabled"`
	// A pointer so an explicit 0 survives marshaling; omitempty on a plain
	// int would drop a legitimate maxSubscribersLimit=0.
	MaxSubscribersLimit *int `json:"maxSubscribersLimit,omitempty"`
}

type SkyWayAuthTokenV3Member struct {
	Id           string                          `json:"id,omitempty"`
	Name         string                          `json:"name,omitempty"`
	Methods      []string                        `json:"methods,omitempty"`
	Publication  *SkyWayAuthTokenV3PubSub        `json:"publication,omitempty"`
	Subscription *SkyWayAuthTokenV3PubSub        `json:"subscription,omitempty"`
	Sfu          *SkyWayAuthTokenV3MemberSfu     `json:"sfu,omitempty"`
}

type SkyWayAuthTokenV3PubSub struct {
	Methods []string `json:"methods,omitempty"`
}

type SkyWayAuthTokenV3MemberSfu struct {
	Enabled bool `json:"enabled"`
	// See SkyWayAuthTokenV3Sfu.MaxSubscribersLimit for why this is a pointer.
	MaxSubscribersLimit *int `json:"maxSubscribersLimit,omitempty"`
}

// DefaultTokenTemplateV3 is a permissive starter template mirroring the v2
// default that ships in .skyway-cli.sample.yaml. The wildcard rooms/member
// entries let downstream users experiment quickly; production users are
// expected to narrow the scope via --set overrides or a custom template.
const DefaultTokenTemplateV3 = `{
  "jti": "JTI_PLACEHOLDER",
  "iat": 0,
  "exp": 0,
  "version": 3,
  "scope": {
    "appId": "APP_ID_PLACEHOLDER",
    "turn": { "enabled": true },
    "analytics": { "enabled": true },
    "rooms": [
      {
        "name": "*",
        "methods": ["create", "close", "updateMetadata"],
        "sfu": { "enabled": true, "maxSubscribersLimit": 99 },
        "member": {
          "name": "*",
          "methods": ["publish", "subscribe", "updateMetadata"],
          "publication": { "methods": ["publish", "unpublish", "updateMetadata", "enable", "disable"] },
          "subscription": { "methods": ["subscribe", "unsubscribe"] }
        }
      }
    ]
  }
}`

// GenerateTokenV3 issues an HS256-signed v3 Auth Token. jti / iat / exp /
// scope.appId are always overwritten with fresh values.
func GenerateTokenV3(tokenTmpl string, appId string, secretKey string, expire int, values []string) (string, error) {
	if tokenTmpl == "" {
		tokenTmpl = DefaultTokenTemplateV3
	}
	modifiedTokenTmpl, err := ModifyTokenTemplate(tokenTmpl, values)
	if err != nil {
		return "", err
	}

	var token SkyWayAuthTokenV3
	if err := json.Unmarshal([]byte(modifiedTokenTmpl), &token); err != nil {
		return "", fmt.Errorf("invalid v3 token template. err: %v tmpl: %s", err, tokenTmpl)
	}

	token.Jti = uuid.New().String()
	token.Iat = int(time.Now().Unix())
	token.Exp = int(time.Now().Add(time.Duration(expire) * time.Second).Unix())
	token.Version = 3
	token.Scope.AppId = appId

	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, token).SignedString([]byte(secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to generate v3 token. err: %v", err)
	}
	return tokenString, nil
}
