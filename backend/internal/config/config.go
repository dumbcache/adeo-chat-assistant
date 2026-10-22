package config

import (
	"fmt"
	"os"
	"strconv"
)

func GetPort() (string, error) {
	port := os.Getenv("ADEO_CHAT_ASSISTANT_PORT")
	if port == "" {
		port = "8080"
	}

	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return "", fmt.Errorf(
			"ADEO_CHAT_ASSISTANT_PORT must be a number between 1 and 65535",
		)
	}

	return port, nil
}

func GetMCPAcceessToken() (string, error) {
	token := os.Getenv("OIC_MCP_ACCESS_TOKEN")
	if token == "" {
		return "", fmt.Errorf("OIC_MCP_ACCESS_TOKEN is empty")
	}

	return token, nil
}

func GetMCPURL() (string, error) {
	url := os.Getenv("OIC_MCP_URL")
	if url == "" {
		return "", fmt.Errorf("OIC_MCP_URL is empty")
	}

	return url, nil
}
