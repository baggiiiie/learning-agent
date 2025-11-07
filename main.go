package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"google.golang.org/genai"
)

func loadAPIKey() string {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		os.Exit(1)
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	if apiKey == "" {
		fmt.Println("Please set the GOOGLE_API_KEY environment variable.")
		os.Exit(1)
	}
	return apiKey
}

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

func main() {
	apiKey := loadAPIKey()
	ctx := context.Background()

	client, err := genai.NewClient(
		ctx,
		&genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		})
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	getUserMessage := func() (string, bool) {
		if !scanner.Scan() {
			return "", false
		}
		return scanner.Text(), true
	}

	agent := NewAgent(client, getUserMessage)
	message, ok := getUserMessage()
	if !ok {
		fmt.Println("No input provided.")
	}

	res, err := agent.client.Models.GenerateContent(
		ctx,
		"gemini-2.0-flash",
		genai.Text(message),
		nil)
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
	}
	fmt.Println(res.Text())
}
