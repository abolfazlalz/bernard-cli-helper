package ai

type Plan struct {
    Summary              string `json:"summary"`
    Script               string `json:"script"`
    Risk                 string `json:"risk"`
    RequiresConfirmation bool   `json:"requires_confirmation"`
    TargetsHint          string `json:"targets_hint"`
}
