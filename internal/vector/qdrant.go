package vector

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

func (c *Client) Search(vector []float64) ([]string, error) {

	body := map[string]interface{}{
		"vector": vector,
		"limit":  3,
	}

	payload, _ := json.Marshal(body)

	resp, err := http.Post(
		c.BaseURL+"/collections/docs/points/search",
		"application/json",
		bytes.NewBuffer(payload),
	)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	return []string{
		"Documento encontrado no Qdrant",
	}, nil
}