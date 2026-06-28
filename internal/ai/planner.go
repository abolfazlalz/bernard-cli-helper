package ai

import "context"

type Planner interface {
    Plan(ctx context.Context, input string) (*Plan, error)
    Summarize(ctx context.Context, input string) (string, error)
}
