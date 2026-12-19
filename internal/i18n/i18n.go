// Package i18n provides shared, embedded UI catalogs and locale negotiation.
package i18n

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

//go:embed locales/*.json
var files embed.FS

var Catalogs = loadCatalogs()

type Language struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	English string `json:"english"`
	RTL     bool   `json:"rtl"`
}

var Languages = []Language{
	{"en", "English", "English", false}, {"zh-CN", "简体中文", "Simplified Chinese", false}, {"zh-TW", "繁體中文", "Traditional Chinese", false},
	{"es", "Español", "Spanish", false}, {"fr", "Français", "French", false}, {"de", "Deutsch", "German", false}, {"pt-BR", "Português (Brasil)", "Brazilian Portuguese", false},
	{"ru", "Русский", "Russian", false}, {"ja", "日本語", "Japanese", false}, {"ko", "한국어", "Korean", false}, {"hi", "हिन्दी", "Hindi", false}, {"id", "Bahasa Indonesia", "Indonesian", false}, {"ar", "العربية", "Arabic", true}, {"he", "עברית", "Hebrew", true},
}

func loadCatalogs() map[string]map[string]string {
	result := map[string]map[string]string{}
	entries, err := files.ReadDir("locales")
	if err != nil {
		panic(err)
	}
	for _, entry := range entries {
		data, err := files.ReadFile("locales/" + entry.Name())
		if err != nil {
			panic(err)
		}
		var messages map[string]string
		if err = json.Unmarshal(data, &messages); err != nil {
			panic(err)
		}
		result[strings.TrimSuffix(entry.Name(), ".json")] = messages
	}
	return result
}
func Valid(code string) bool { return code == "" || code == "auto" || Catalogs[code] != nil }
func Match(tag string) string {
	tag = strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
	if strings.HasPrefix(tag, "zh") {
		if strings.Contains(tag, "hant") || strings.Contains(tag, "-tw") || strings.Contains(tag, "-hk") || strings.Contains(tag, "-mo") {
			return "zh-TW"
		}
		return "zh-CN"
	}
	base := strings.Split(tag, "-")[0]
	if base == "pt" {
		return "pt-BR"
	}
	if base == "iw" {
		return "he"
	}
	if base == "in" {
		return "id"
	}
	if Catalogs[base] != nil {
		return base
	}
	return ""
}
func Resolve(selected string, preferred []string) string {
	if selected != "" && selected != "auto" {
		if code := Match(selected); code != "" {
			return code
		}
	}
	for _, tag := range preferred {
		if code := Match(tag); code != "" {
			return code
		}
	}
	return "en"
}
func T(locale, key string, args map[string]string) string {
	value := Catalogs[locale][key]
	if value == "" {
		value = Catalogs["en"][key]
	}
	if value == "" {
		value = key
	}
	for name, text := range args {
		value = strings.ReplaceAll(value, "{"+name+"}", text)
	}
	return value
}
func SourceKey(text string) string {
	for key, value := range Catalogs["zh-CN"] {
		if value == text {
			return key
		}
	}
	return ""
}

const Prefix = "__FAYLUM_I18N__:"

type Message struct {
	Key  string            `json:"key"`
	Args map[string]string `json:"args,omitempty"`
}

func Encode(key string, args map[string]string) string {
	data, _ := json.Marshal(Message{key, args})
	return Prefix + string(data)
}
func UIError(err error) error {
	if err == nil {
		return nil
	}
	var localized *Error
	if errors.As(err, &localized) {
		return fmt.Errorf("%s", Encode(localized.Key, map[string]string{"detail": EnglishDetail(localized.Cause.Error()), "original": localized.Cause.Error()}))
	}
	text := err.Error()
	if strings.HasPrefix(text, Prefix) {
		return err
	}
	if key := SourceKey(text); key != "" {
		return fmt.Errorf("%s", Encode(key, nil))
	}
	return fmt.Errorf("%s", Encode("error.general", map[string]string{"detail": EnglishDetail(text), "original": text}))
}

// Error retains a stable UI message key while preserving the original cause.
type Error struct {
	Key   string
	Cause error
}

func (e *Error) Error() string { return e.Cause.Error() }
func (e *Error) Unwrap() error { return e.Cause }
func Wrap(key string, err error) error {
	if err == nil {
		return nil
	}
	return &Error{key, err}
}
