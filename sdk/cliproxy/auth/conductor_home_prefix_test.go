package auth

import "testing"

func TestHomeDispatchModelStripsSelectedAuthNativePrefix(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	auth := &Auth{
		Prefix: "codex-csil",
		Attributes: map[string]string{
			homeUpstreamModelAttributeKey: "codex-csil/gpt-5.6-sol",
		},
	}

	models, _, _, _ := manager.executionModelCandidatesWithAlias(auth, "codex-csil/gpt-5.6-sol")
	if len(models) != 1 || models[0] != "gpt-5.6-sol" {
		t.Fatalf("execution models = %v, want [gpt-5.6-sol]", models)
	}
}

func TestHomeDispatchModelKeepsDifferentNativePrefix(t *testing.T) {
	manager := NewManager(nil, nil, nil)
	auth := &Auth{
		Prefix: "codex-dongwu",
		Attributes: map[string]string{
			homeUpstreamModelAttributeKey: "codex-csil/gpt-5.6-sol",
		},
	}

	models, _, _, _ := manager.executionModelCandidatesWithAlias(auth, "codex-csil/gpt-5.6-sol")
	if len(models) != 1 || models[0] != "codex-csil/gpt-5.6-sol" {
		t.Fatalf("execution models = %v, want unmatched prefix preserved", models)
	}
}
