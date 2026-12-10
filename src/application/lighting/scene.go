package lighting

import "context"

// SceneState is the Cluster's own catalog, independent of member-device effects.
type SceneEffect struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type SceneState struct {
	Revision   uint64        `json:"revision"`
	Profile    string        `json:"profile"`
	Brightness int           `json:"brightness"`
	Effects    []SceneEffect `json:"effects"`
	Members    []string      `json:"members"`
	Operations []string      `json:"operations"`
	Renderer   string        `json:"renderer"`
}
type SceneCommand struct {
	ExpectedRevision uint64 `json:"expectedRevision"`
	Profile          string `json:"profile"`
	Brightness       *int   `json:"brightness"`
}
type SceneResult struct {
	Status      string      `json:"status"`
	Message     string      `json:"message"`
	Persistence string      `json:"persistence"`
	State       *SceneState `json:"state,omitempty"`
}

// SceneDriver checks the revision and applies both fields inside the same
// lifecycle boundary used by legacy writers. It owns persistence verification.
type SceneDriver interface {
	Scene() (SceneState, error)
	ApplyScene(context.Context, SceneCommand) SceneResult
}
type SceneService struct{ Driver SceneDriver }

func (s SceneService) Apply(ctx context.Context, c SceneCommand) SceneResult {
	if c.ExpectedRevision == 0 || c.Profile == "" || c.Brightness == nil || *c.Brightness < 0 || *c.Brightness > 100 {
		return SceneResult{Status: "invalid", Message: "Choose a published effect, brightness from 0 to 100, and a current revision.", Persistence: "unchanged"}
	}
	return s.Driver.ApplyScene(ctx, c)
}
