package rag

import (
	"context"
	"fmt"
	"strings"

	"ai-poc/internal/llm"
	"ai-poc/internal/memory"
	"ai-poc/internal/vector"
)

type Service struct {
	llm    *llm.Client
	vector vector.Searcher
	memory *memory.Store
}

func New(
	llmClient *llm.Client,
	vectorClient vector.Searcher,
	memoryStore *memory.Store,
) *Service {

	return &Service{
		llm:    llmClient,
		vector: vectorClient,
		memory: memoryStore,
	}
}

func (s *Service) Ask(
	userID string,
	question string,
) (string, error) {

	history, _ := s.memory.Get(userID)

	contextDocs, err := s.vector.Search(context.Background(), nil, 3)
	if err != nil {
		return "", err
	}

	prompt := fmt.Sprintf(`
Você é um assistente corporativo.

Histórico:
%s

Documentos:
%s

Pergunta:
%s

Responda usando apenas os documentos.
`,
		history,
		strings.Join(contextDocs, "\n"),
		question,
	)

	response, err := s.llm.Generate(prompt)
	if err != nil {
		return "", err
	}

	_ = s.memory.Save(
		userID,
		history+"\n"+question,
	)

	return response, nil
}
