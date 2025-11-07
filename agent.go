package main

import (
	"google.golang.org/genai"
)

func NewAgent(client *genai.Client, getUserMessage func() (string, bool)) *Agent {
	return &Agent{
		client:         client,
		getUserMessage: getUserMessage,
	}
}

type Agent struct {
	client         *genai.Client
	getUserMessage func() (string, bool)
}
