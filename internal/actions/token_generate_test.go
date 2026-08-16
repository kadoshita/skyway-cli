package actions_test

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/kadoshita/skyway-cli/internal/actions"
)

func decodeJWTPayload(t *testing.T, tokenString string) map[string]interface{} {
	t.Helper()
	parts := strings.Split(strings.TrimSpace(tokenString), ".")
	if len(parts) != 3 {
		t.Fatalf("unexpected token shape: %s", tokenString)
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("failed to base64-decode payload: %v", err)
	}
	var decoded map[string]interface{}
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}
	return decoded
}

func TestModifyTokenTemplate(t *testing.T) {
	t.Run("true/false/数値のoverrideはJSON上でも同じ型になる", func(t *testing.T) {
		tmpl := `{"scope":{"rooms":[{"sfu":{"enabled":false,"maxSubscribersLimit":99}}]}}`
		modified, err := actions.ModifyTokenTemplate(tmpl, []string{
			"scope.rooms.0.sfu.enabled=true",
			"scope.rooms.0.sfu.maxSubscribersLimit=0",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(modified), &decoded); err != nil {
			t.Fatalf("failed to unmarshal: %v", err)
		}
		sfu := decoded["scope"].(map[string]interface{})["rooms"].([]interface{})[0].(map[string]interface{})["sfu"].(map[string]interface{})
		if enabled, ok := sfu["enabled"].(bool); !ok || !enabled {
			t.Errorf("enabled should be JSON boolean true, got %#v", sfu["enabled"])
		}
		if max, ok := sfu["maxSubscribersLimit"].(float64); !ok || max != 0 {
			t.Errorf("maxSubscribersLimit should be JSON number 0, got %#v", sfu["maxSubscribersLimit"])
		}
	})

	t.Run("文字列のoverrideは従来通りJSON文字列になる", func(t *testing.T) {
		tmpl := `{"scope":{"rooms":[{"name":"*"}]}}`
		modified, err := actions.ModifyTokenTemplate(tmpl, []string{"scope.rooms.0.name=lesson-*"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var decoded map[string]interface{}
		if err := json.Unmarshal([]byte(modified), &decoded); err != nil {
			t.Fatalf("failed to unmarshal: %v", err)
		}
		name := decoded["scope"].(map[string]interface{})["rooms"].([]interface{})[0].(map[string]interface{})["name"]
		if name != "lesson-*" {
			t.Errorf("name should be \"lesson-*\", got %#v", name)
		}
	})
}

func TestGenerateTokenV3SFUOverride(t *testing.T) {
	t.Run("SFU有効時にmaxSubscribersLimit=0を指定すると出力から消えない", func(t *testing.T) {
		tokenString, err := actions.GenerateTokenV3("", appId, secretKey, 3600, []string{
			"scope.rooms.0.sfu.enabled=true",
			"scope.rooms.0.sfu.maxSubscribersLimit=0",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		decoded := decodeJWTPayload(t, tokenString)
		sfu := decoded["scope"].(map[string]interface{})["rooms"].([]interface{})[0].(map[string]interface{})["sfu"].(map[string]interface{})
		max, ok := sfu["maxSubscribersLimit"]
		if !ok {
			t.Fatal("maxSubscribersLimit should be present when explicitly set to 0")
		}
		if max != float64(0) {
			t.Errorf("maxSubscribersLimit should be 0, got %#v", max)
		}
	})

	t.Run("SFU無効時はmaxSubscribersLimitを指定しない", func(t *testing.T) {
		tmpl, err := actions.DeleteTokenTemplateKeys(actions.DefaultTokenTemplateV3,
			[]string{"scope.rooms.0.sfu.maxSubscribersLimit"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		tokenString, err := actions.GenerateTokenV3(tmpl, appId, secretKey, 3600, []string{
			"scope.rooms.0.sfu.enabled=false",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		decoded := decodeJWTPayload(t, tokenString)
		sfu := decoded["scope"].(map[string]interface{})["rooms"].([]interface{})[0].(map[string]interface{})["sfu"].(map[string]interface{})
		if enabled, ok := sfu["enabled"].(bool); !ok || enabled {
			t.Errorf("enabled should be JSON boolean false, got %#v", sfu["enabled"])
		}
		if _, ok := sfu["maxSubscribersLimit"]; ok {
			t.Errorf("maxSubscribersLimit should not be present, got %#v", sfu["maxSubscribersLimit"])
		}
	})
}
