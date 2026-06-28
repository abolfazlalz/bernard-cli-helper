package ollama

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
)

type Message struct {
    Role    string `json:"role"`
    Content string `json:"content"`
}

type ChatRequest struct {
    Model    string    `json:"model"`
    Messages []Message `json:"messages"`
    Stream   bool      `json:"stream"`
}

type ChatResponse struct {
    Model      string  `json:"model"`
    Message    Message `json:"message"`
    Done       bool    `json:"done"`
    DoneReason string  `json:"done_reason,omitempty"`
}

type Client struct {
    baseURL    string
    httpClient *http.Client
    model      string
}

func NewClient(baseURL, model string) *Client {
    return &Client{
        baseURL: baseURL,
        model:   model,
        httpClient: &http.Client{
            Timeout: 120 * time.Second,
        },
    }
}

func (c *Client) Chat(ctx context.Context, messages []Message) (string, error) {
    reqBody := ChatRequest{
        Model:    c.model,
        Messages: messages,
        Stream:   false,
    }

    b, err := json.Marshal(reqBody)
    if err != nil {
        return "", fmt.Errorf("marshal request: %w", err)
    }

    req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(b))
    if err != nil {
        return "", fmt.Errorf("create request: %w", err)
    }
    req.Header.Set("Content-Type", "application/json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return "", fmt.Errorf("do request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("ollama error: status=%d body=%s", resp.StatusCode, string(body))
    }

    var out ChatResponse
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
        return "", fmt.Errorf("decode response: %w", err)
    }

    return out.Message.Content, nil
}
