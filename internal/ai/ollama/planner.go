package ollama

import (
    "context"
    "encoding/json"
    "fmt"

    "fleet-ollama-example/internal/ai"
)

type Planner struct {
    client *Client
}

func NewPlanner(client *Client) *Planner {
    return &Planner{client: client}
}

func (p *Planner) Plan(ctx context.Context, input string) (*ai.Plan, error) {
    prompt := `You are an infrastructure automation planner.
Return ONLY valid JSON with this schema:
{
  "summary": "string",
  "script": "string",
  "risk": "low|medium|high",
  "requires_confirmation": true,
  "targets_hint": "string"
}`

    reply, err := p.client.Chat(ctx, []Message{
        {Role: "system", Content: prompt},
        {Role: "user", Content: input},
    })
    if err != nil {
        return nil, err
    }

    var plan ai.Plan
    if err := json.Unmarshal([]byte(reply), &plan); err != nil {
        return nil, fmt.Errorf("invalid JSON from model: %w; raw=%s", err, reply)
    }

    return &plan, nil
}

func (p *Planner) Summarize(ctx context.Context, input string) (string, error) {
    prompt := "You are an infrastructure execution summarizer. Return a concise operational summary."
    return p.client.Chat(ctx, []Message{
        {Role: "system", Content: prompt},
        {Role: "user", Content: input},
    })
}
