package model

type Message struct {
	Type     string `json:"type"`
	UserName string `json:"user_name,omitempty"`
	Data     string `json:"data,omitempty"`
}
