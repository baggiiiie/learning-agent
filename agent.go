package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"google.golang.org/genai"
)

func NewAgent(client *genai.Client, getUserMessage func() (string, bool), tools []ToolDefinition) *Agent {
	return &Agent{
		client:         client,
		getUserMessage: getUserMessage,
		tools:          tools,
	}
}

type Agent struct {
	client         *genai.Client
	getUserMessage func() (string, bool)
	tools          []ToolDefinition
}

func (a *Agent) Run(ctx context.Context, client *genai.Client) error {
	conversation := []*genai.Content{}
	var fds []*genai.FunctionDeclaration
	for _, t := range a.tools {
		fds = append(fds, &genai.FunctionDeclaration{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.InputSchema,
		})
	}
	tool := &genai.Tool{FunctionDeclarations: fds}
	fmt.Println("Chat with agent (use 'ctrl-c' to quit)")
	chat, err := client.Chats.Create(
		ctx,
		"gemini-2.0-flash",
		&genai.GenerateContentConfig{Tools: []*genai.Tool{tool}},
		conversation,
	)
	if err != nil {
		fmt.Println("error creating chat")
		os.Exit(1)
	}
	var contents []*genai.Content // Declared once here
	for {
		fmt.Print("\u001b[94mYou\u001b[0m: ")
		userInput, ok := a.getUserMessage()
		if !ok {
			break
		}
		part := genai.Part{Text: userInput}
		p := make([]*genai.Part, 1)
		p[0] = &part
		contents = contents[:0] // Clear contents for new message
		for result, err := range chat.SendMessageStream(ctx, convertParts(p)...) {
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
			if len(mergedContent.Parts) > 0 && mergedContent.Parts[0].FunctionCall != nil {
				fc := mergedContent.Parts[0].FunctionCall
				fmt.Printf("\u001b[92mcalling tool\u001b[0m: %s\n", fc.Name)
				tool, ok := a.findTool(fc.Name)
				if !ok {
					fmt.Printf("unknown tool: %s\n", fc.Name)
					continue
				}
				argsBytes, err := json.Marshal(fc.Args)
				if err != nil {
					fmt.Printf("error marshaling tool arguments: %s\n", err)
					continue
				}
				result, err := tool.Function(argsBytes)
				if err != nil {
					fmt.Printf("error executing tool: %s\n", err)
					continue
				}
				responseMap := map[string]any{"result": result}
				p = append(p, &genai.Part{
					FunctionResponse: &genai.FunctionResponse{
						Name:     fc.Name,
						Response: responseMap,
					},
				})
				contents = contents[:0] // Clear contents for new message after tool call
				for result, err := range chat.SendMessageStream(ctx, convertParts(p)...) {
					if err != nil {
						fmt.Println(err)
						os.Exit(1)
					}
					if len(result.Candidates) > 0 && result.Candidates[0].Content != nil {
						contents = append(contents, result.Candidates[0].Content)
					}
				}
				mergedContent = mergeContents(contents)
			}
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

func (a *Agent) findTool(name string) (ToolDefinition, bool) {
	for _, t := range a.tools {
		if t.Name == name {
			return t, true
		}
	}
	return ToolDefinition{}, false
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

func convertParts(parts []*genai.Part) []genai.Part {
	converted := make([]genai.Part, len(parts))
	for i, p := range parts {
		converted[i] = *p
	}
	return converted
}
