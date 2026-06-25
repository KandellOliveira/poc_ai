package llm

import (
	"bytes"
	"encoding/json"
	"net/http"
)

type Client struct {
	BaseURL string
}

func New(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
	}
}

type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type GenerateResponse struct {
	Response string `json:"response"`
}

func (c *Client) Generate(prompt string) (string, error) {

	req := GenerateRequest{
		Model:  "llama3",
		Prompt: prompt,
		Stream: false,
	}

	body, _ := json.Marshal(req)

	resp, err := http.Post(
		c.BaseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	var response GenerateResponse

	err = json.NewDecoder(resp.Body).Decode(&response)

	return response.Response, err
}