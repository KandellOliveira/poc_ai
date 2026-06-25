# AI POC

Proof of Concept de um sistema de IA que utiliza RAG (Retrieval-Augmented Generation) para responder perguntas sobre políticas da empresa.

## Tabela de Conteúdos

- [Características](#características)
- [Pré-requisitos](#pré-requisitos)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Arquitetura](#arquitetura)
- [Como Começar](#como-começar)
- [Exemplos de Uso](#exemplos-de-uso)
- [Tecnologias](#tecnologias)

## Características

- API REST em Go com framework Fiber
- Integração com LLM Llama 3 via Ollama
- Cache com Redis
- Vector database com Qdrant
- Retrieval-Augmented Generation (RAG) para busca inteligente
- Suporte a consultas sobre políticas empresariais

## Pré-requisitos

- Docker e Docker Compose
- Go 1.20+
- cURL (para testes)

## Estrutura do Projeto

```
├── cmd/
│   └── api/
│       └── main.go                 # Entrada da aplicação
├── internal/
│   ├── api/
│   │   └── handler.go              # Handlers HTTP
│   ├── rag/
│   │   └── service.go              # Lógica RAG
│   ├── vector/
│   │   └── qdrant.go               # Integração Vector DB
│   ├── llm/
│   │   └── ollama.go               # Integração LLM
│   └── memory/
│       └── redis.go                # Cache
├── docker-compose.yaml             # Configuração dos serviços
└── README.md
```

## Arquitetura

```
                 +-------------+
                 |   Cliente   |
                 | (Postman)   |
                 +------+------+
                        |
                        v
                 +-------------+
                 | Go API      |
                 | Fiber       |
                 +------+------+
                        |
        +---------------+---------------+
        |                               |
        v                               v

 +-------------+                +-------------+
 | Redis       |                | Qdrant      |
 | Cache       |                | Vector DB   |
 +-------------+                +-------------+
        |                               |
        +---------------+---------------+
                        |
                        v
                +---------------+
                | Ollama        |
                | Llama 3       |
                +---------------+
```

## Como Começar

### 1. Iniciar os serviços

```bash
docker compose up -d
```

### 2. Baixar o modelo Llama 3

```bash
docker exec -it <container_ollama> ollama pull llama3
```

### 3. Executar a aplicação
# Rodar a aplicação
```bash
go run cmd/api/main.go
```
# Ou usar o binário compilado
./api

# Recompilar após mudanças
```bash
go build -o api ./cmd/api
```

A API estará disponível em `http://localhost:8080`

## Exemplos de Uso

### Consultar sobre políticas da empresa

```bash
curl --location 'http://localhost:8080/ask' \
  --header 'Content-Type: application/json' \
  --data '{
    "user_id": "kandell",
    "question": "qual a política de férias?"
  }'
```

**Resposta esperada:** A API retornará uma resposta baseada nos documentos indexados no Qdrant.

## Tecnologias

| Componente | Tecnologia |
|-----------|-----------|
| Linguagem | Go |
| Web Framework | Fiber |
| LLM | Ollama + Llama 3 |
| Vector DB | Qdrant |
| Cache | Redis |
| Orquestração | Docker Compose |

