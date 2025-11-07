package main

import (
	"context"
	"fmt"
	"os"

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

func (a *Agent) Run(ctx context.Context, client *genai.Client) error {
	conversation := []*genai.Content{}

	fmt.Println("Chat with agent (use 'ctrl-c' to quit)")
	chat, err := client.Chats.Create(ctx, "gemini-2.0-flash", nil, conversation)
	if err != nil {
		fmt.Println("error creating chat")
		os.Exit(1)
	}

	for {
		fmt.Print("\u001b[94mYou\u001b[0m: ")
		userInput, ok := a.getUserMessage()
		if !ok {
			break
		}

		part := genai.Part{Text: userInput}
		p := make([]genai.Part, 1)
		p[0] = part

		var contents []*genai.Content

		for result, err := range chat.SendMessageStream(ctx, p...) {
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			if len(result.Candidates) > 0 && result.Candidates[0].Content != nil {
				contents = append(contents, result.Candidates[0].Content)
			}
		}
		mergedContent := mergeContents(contents)
		if mergedContent != nil {
			// Print all text from merged content
			var fullText string
			for _, part := range mergedContent.Parts {
				if part.Text != "" {
					fullText += part.Text
				}
			}
			fmt.Printf("\u001b[93mAgent\u001b[0m: %s\n", fullText)
		}

	}

	return nil
}

func mergeContents(contents []*genai.Content) *genai.Content {
	if len(contents) == 0 {
		return nil
	}

	var allParts []*genai.Part
	var role string

	// Collect all parts from all contents
	for _, content := range contents {
		if content != nil {
			if role == "" {
				role = content.Role
			}
			allParts = append(allParts, content.Parts...)
		}
	}

	return &genai.Content{
		Role:  role,
		Parts: allParts,
	}
}
