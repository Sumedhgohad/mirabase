package main

import (
	"context"
	"strings"
	"testing"
)

func TestBranchUnknownSubcommandWithoutSpaceOrAPIKey(t *testing.T) {
	t.Setenv("MIRABASE_SPACE", "")
	t.Setenv("MIRABASE_API_KEY", "")

	err := cmdBranch(context.Background(), []string{"bogus"})

	if err == nil {
		t.Fatal("expected an error for unknown subcommand")
	}

	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("error should name the unknown subcommand: %v", err)
	}

	if !strings.Contains(err.Error(), branchUsage) {
		t.Errorf("error should include branch usage: %v", err)
	}

	if strings.Contains(err.Error(), "--space is required") {
		t.Errorf("should report unknown subcommand before checking space: %v", err)
	}
}
