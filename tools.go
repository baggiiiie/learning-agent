package main

import (
	"encoding/json"
	"os"

	"google.golang.org/genai"
)

type ToolDefinition struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	InputSchema *genai.Schema `json:"input_schema"`
	Function    func(input json.RawMessage) (string, error)
}

func readFileTool() ToolDefinition {
	readFileFunc := func(input json.RawMessage) (string, error) {
		var args struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(input, &args); err != nil {
			return "", err
		}
		content, err := os.ReadFile(args.Path)
		if err != nil {
			return "", err
		}
		return string(content), nil
	}

	return ToolDefinition{
		Name:        "readFile",
		Description: "Reads the content of a file.",
		InputSchema: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"path": {
					Type:        genai.TypeString,
					Description: "The path to the file.",
				},
			},
			Required: []string{"path"},
		},
		Function: readFileFunc,
	}
}

func defineTools() []ToolDefinition {
	return []ToolDefinition{
		readFileTool(),
	}
}
