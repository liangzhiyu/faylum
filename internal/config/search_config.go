package config

import "errors"

var TavilyProfile = Profile{ID: "tool-tavily", BaseURL: "https://api.tavily.com"}

type SearchSettings struct {
	MaxCalls   int    `json:"maxCalls"`
	MaxResults int    `json:"maxResults"`
	Depth      string `json:"depth"`
}

func defaultSearchSettings() SearchSettings { return SearchSettings{3, 5, "basic"} }
func (s SearchSettings) Normalized() SearchSettings {
	if s.MaxResults == 0 {
		s.MaxResults = 5
	}
	if s.Depth == "" {
		s.Depth = "basic"
	}
	return s
}
func (s SearchSettings) validate() error {
	s = s.Normalized()
	if s.MaxCalls < 0 || s.MaxCalls > 100 {
		return errors.New("搜索次数应为 0–100，0 表示不限次数")
	}
	if s.MaxResults < 1 || s.MaxResults > 20 {
		return errors.New("每次搜索结果数应为 1–20")
	}
	if s.Depth != "basic" && s.Depth != "advanced" {
		return errors.New("搜索深度应为 basic 或 advanced")
	}
	return nil
}
