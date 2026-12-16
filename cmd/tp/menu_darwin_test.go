package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestMenuBootstrapRetriesLaunchdReload(t *testing.T) {
	failure := errors.New("launchctl failed")
	attempts := 0
	err := bootstrapMenuAgent(context.Background(), func(context.Context) ([]byte, error) {
		attempts++
		if attempts == 1 {
			return []byte("Bootstrap failed: 5: Input/output error"), failure
		}
		return nil, nil
	}, 0)
	if err != nil || attempts != 2 {
		t.Fatalf("bootstrap attempts=%d: %v", attempts, err)
	}
	err = bootstrapMenuAgent(context.Background(), func(context.Context) ([]byte, error) {
		attempts++
		return []byte("Bootstrap failed: 2: No such file or directory"), failure
	}, 0)
	if !errors.Is(err, failure) || attempts != 3 {
		t.Fatalf("unexpected retry for permanent failure, attempts=%d: %v", attempts, err)
	}
}

func TestMenuSetupRequiresConsent(t *testing.T) {
	var output, diagnostics bytes.Buffer
	if err := setupMenu("https://teleport.example.test", strings.NewReader("no\n"), &output, &diagnostics); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diagnostics.String(), "[y/N]") || !strings.Contains(output.String(), "skipped") {
		t.Fatalf("decline must skip installation: %s, %s", output.String(), diagnostics.String())
	}
}
