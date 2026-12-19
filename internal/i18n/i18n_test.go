package i18n

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestCatalogCompletenessAndPlaceholders(t *testing.T) {
	if len(Catalogs) != 14 {
		t.Fatalf("catalog count %d", len(Catalogs))
	}
	placeholder := regexp.MustCompile(`\{[a-zA-Z]+\}`)
	for locale, messages := range Catalogs {
		for key, english := range Catalogs["en"] {
			value := messages[key]
			if value == "" {
				t.Errorf("%s missing %s", locale, key)
			}
			expected := placeholder.FindAllString(english, -1)
			actual := placeholder.FindAllString(value, -1)
			if strings.Join(expected, ",") != strings.Join(actual, ",") {
				t.Errorf("%s %s placeholders differ", locale, key)
			}
		}
	}
}
func TestResolve(t *testing.T) {
	for _, tc := range []struct {
		selected  string
		preferred []string
		want      string
	}{
		{"", []string{"zh-Hant-HK"}, "zh-TW"}, {"auto", []string{"it-IT", "de-CH"}, "de"}, {"", []string{"pt-PT"}, "pt-BR"},
		{"ja", []string{"zh-CN"}, "ja"}, {"auto", []string{"ar-SA"}, "ar"}, {"", []string{"iw-IL"}, "he"}, {"", nil, "en"},
	} {
		if got := Resolve(tc.selected, tc.preferred); got != tc.want {
			t.Errorf("%+v got %s", tc, got)
		}
	}
	if T("missing", "settings.title", nil) != "Settings" {
		t.Fatal("English fallback failed")
	}
}
func TestErrorEnvelope(t *testing.T) {
	err := UIError(Wrap("error.config", &testError{}))
	var message Message
	if !strings.HasPrefix(err.Error(), Prefix) {
		t.Fatal("no error envelope")
	}
	if json.Unmarshal([]byte(strings.TrimPrefix(err.Error(), Prefix)), &message) != nil || message.Key != "error.config" || message.Args["detail"] != "Invalid tool name" {
		t.Fatal("invalid error payload")
	}
}

type testError struct{}

func (*testError) Error() string { return "工具名称无效" }
