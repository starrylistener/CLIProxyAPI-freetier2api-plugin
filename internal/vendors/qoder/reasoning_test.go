package qoder

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

func TestEffortDirectory(t *testing.T) {
	models := extractModels([]any{map[string]any{
		"key": "fixture-ds", "display_name": "DeepSeek Flash", "enable": true, "is_reasoning": false,
		"thinking_config": map[string]any{
			"enabled":  map[string]any{"efforts": map[string]any{"low": map[string]any{}, "high": map[string]any{"is_default": true}, "max": true, "other": "unsupported", "medium": false}},
			"disabled": map[string]any{},
		},
	}})
	v := &adapter{}
	registered := v.modelsToPluginAPI(models)
	if len(registered) != 1 || registered[0].Thinking == nil || !registered[0].Thinking.ZeroAllowed || !reflect.DeepEqual(registered[0].Thinking.Levels, []string{"low", "high", "max", "none"}) || !strings.Contains(registered[0].Description, "reasoning_effort=low,high,max,none") {
		t.Fatalf("unexpected capabilities: %+v", registered)
	}
	b := &Bridge{region: RegionCN}
	b.efforts.replace(models)
	if _, err := b.effortModel(context.Background(), "qodercn-deepseek-flash", "low"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.effortModel(context.Background(), "qoderglobal-deepseek-flash", "low"); err == nil {
		t.Fatal("cross-region prefix accepted")
	}
	if m, err := b.effortModel(context.Background(), "deepseek-flash", "low"); err != nil || m.Key != "fixture-ds" {
		t.Fatal("model not available", err)
	}
	if _, err := b.effortModel(context.Background(), "deepseek-flash", "medium"); err == nil {
		t.Fatal("unknown level accepted")
	}
	other := &Bridge{}
	other.efforts.replace([]Model{{Key: "other", DisplayName: "DeepSeek Flash", Enable: true, Efforts: []string{"high"}}})
	if _, err := other.effortModel(context.Background(), "deepseek-flash", "low"); err == nil {
		t.Fatal("capabilities crossed VPCs")
	}
	if _, err := other.effortModel(context.Background(), "deepseek-flash", "none"); err == nil {
		t.Fatal("disabled without explicit support")
	}
	if _, err := other.effortModel(context.Background(), "missing", "high"); err == nil {
		t.Fatal("invented model")
	}
	old := v.modelsToPluginAPI([]Model{{Key: "old", DisplayName: "Old", Enable: true, IsReasoning: true}})
	if len(old) != 1 || old[0].Thinking != nil || strings.Contains(old[0].Description, "reasoning_effort") {
		t.Fatal("inferred levels without directory evidence")
	}
}

func TestEffortInput(t *testing.T) {
	for _, tc := range []struct {
		body, want string
		invalid    bool
	}{
		{`{}`, "", false},
		{`{"reasoning_effort":"auto"}`, "", false},
		{`{"reasoning_effort":"LOW"}`, "low", false},
		{`{"thinking":{"type":"disabled"}}`, "none", false},
		{`{"reasoning_effort":"medium"}`, "medium", false},
		{`{"reasoning_effort":"max"}`, "max", false},
		{`{"reasoning_effort":"fast"}`, "", true},
		{`{"reasoning_effort":123}`, "", true},
		{`{"reasoning_effort":{}}`, "", true},
	} {
		r, err := decodeChatRequest([]byte(tc.body))
		if (err != nil) != tc.invalid || r.Effort != tc.want {
			t.Errorf("bad effort %s => %q (%v)", tc.body, r.Effort, err)
		}
	}
}
