// Package agent is the UI-facing contract. Conversation history belongs to the backend.
package agent

import "context"

type Dialog struct {
	ID, Method, Title, Message, Placeholder, Prefill string
	Options                                          []string
	Timeout                                          int
}
type DialogAnswer struct {
	Value     string `json:"value"`
	Confirmed bool   `json:"confirmed"`
	Cancelled bool   `json:"cancelled"`
}
type Options struct {
	Shared bool

	Provider                         string
	AuthRevision                     uint64
	Ask                              func(context.Context, Dialog) DialogAnswer `json:"-"`
	BaseURL, API, Model, Key, System string
	MaxTokens, ContextWindow         int
	Headers                          map[string]string
	SearchEnabled                    bool
	SearchKey                        string
	SearchMaxCalls, SearchMaxResults int
	SearchDepth                      string
	Tools                            []string
	Extensions                       []string
	WorkingDirectory                 string
}
type Event struct {
	Kind, Text string
	IsError    bool
}
type Client interface {
	Prompt(context.Context, Options, uint64, string, func(Event)) error
	Close() error
}
