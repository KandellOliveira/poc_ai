package vector

import (
	"context"

	"github.com/qdrant/go-client/qdrant"
)

const defaultCollection = "docs"

type Searcher interface {
	Search(ctx context.Context, query []float32, limit uint64) ([]string, error)
	Close() error
}

type Client struct {
	qClient *qdrant.Client
}

func New(host string, port int) (*Client, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: host,
		Port: port,
	})
	if err != nil {
		return nil, err
	}

	return &Client{qClient: client}, nil
}

func (c *Client) Close() error {
	if c.qClient == nil {
		return nil
	}
	return c.qClient.Close()
}

func (c *Client) Search(ctx context.Context, query []float32, limit uint64) ([]string, error) {
	if len(query) == 0 {
		return nil, nil
	}

	results, err := c.qClient.Query(ctx, &qdrant.QueryPoints{
		CollectionName: defaultCollection,
		Query:          qdrant.NewQuery(query...),
		Limit:          qdrant.PtrOf(limit),
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, err
	}

	docs := make([]string, 0, len(results))
	for _, hit := range results {
		if payload, ok := hit.Payload["texto"]; ok {
			docs = append(docs, payload.GetStringValue())
			continue
		}
		docs = append(docs, "")
	}

	return docs, nil
}

func (c *Client) CreateCollection(ctx context.Context, collection string, size uint64, distance qdrant.Distance) error {
	_, err := c.qClient.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     size,
			Distance: distance,
		}),
	})
	return err
}

func (c *Client) Upsert(ctx context.Context, collection string, points []*qdrant.PointStruct) error {
	_, err := c.qClient.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection,
		Points:         points,
	})
	return err
}
