package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runCLI(args ...string) (int, map[string]any, string) {
	buf := &bytes.Buffer{}
	code := Run(args, buf)
	text := buf.String()
	var envelope map[string]any
	if strings.HasPrefix(strings.TrimSpace(text), "{") {
		_ = json.Unmarshal([]byte(text), &envelope)
	}
	return code, envelope, text
}

func TestVersionIsOK(t *testing.T) {
	code, envelope, _ := runCLI("version")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if envelope["ok"] != true || envelope["command"] != "version" {
		t.Fatalf("envelope = %+v", envelope)
	}
}

func TestUnknownCommandIsArgsFailure(t *testing.T) {
	code, envelope, _ := runCLI("teleport")
	if code != 2 {
		t.Fatalf("exit = %d", code)
	}
	errObject := envelope["error"].(map[string]any)
	if errObject["code"] != "INVALID_ARGS" {
		t.Fatalf("code = %v", errObject["code"])
	}
}

func TestUnknownFlagIsRefused(t *testing.T) {
	code, envelope, _ := runCLI("snapshot", "--bogus", "1")
	if code != 2 {
		t.Fatalf("exit = %d", code)
	}
	errObject := envelope["error"].(map[string]any)
	if !strings.Contains(errObject["message"].(string), "unknown flag") {
		t.Fatalf("message = %v", errObject["message"])
	}
}

func TestSnapshotNeedsTarget(t *testing.T) {
	code, envelope, _ := runCLI("snapshot")
	if code != 2 {
		t.Fatalf("exit = %d", code)
	}
	errObject := envelope["error"].(map[string]any)
	if errObject["code"] != "INVALID_ARGS" {
		t.Fatalf("code = %v", errObject["code"])
	}
	disposition := errObject["disposition"].(map[string]any)
	if disposition["retry"] != "safe" {
		t.Fatalf("refusal must be safe to retry, got %v", disposition)
	}
}

func TestBareRefIsRefused(t *testing.T) {
	code, envelope, _ := runCLI("get", "@e1")
	if code != 2 {
		t.Fatalf("exit = %d", code)
	}
	errObject := envelope["error"].(map[string]any)
	if errObject["code"] != "INVALID_ARGS" {
		t.Fatalf("code = %v", errObject["code"])
	}
}
