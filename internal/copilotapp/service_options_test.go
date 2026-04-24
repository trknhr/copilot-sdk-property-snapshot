package copilotapp

import (
	"testing"

	"propertysnapshot/internal/config"
)

func TestBuildClientOptionsWithCLIURL(t *testing.T) {
	t.Parallel()

	service := New(config.Config{
		CopilotCLIURL:   "http://copilot-cli:4321",
		CopilotCLIPath:  "/should/not/be/used",
		CopilotLogLevel: "error",
	})

	options := service.buildClientOptions("gho_user_token")

	if options.CLIUrl != "http://copilot-cli:4321" {
		t.Fatalf("unexpected CLIUrl: %q", options.CLIUrl)
	}
	if options.GitHubToken != "" {
		t.Fatalf("expected GitHubToken to be empty in external CLI mode, got %q", options.GitHubToken)
	}
	if options.UseLoggedInUser != nil {
		t.Fatal("expected UseLoggedInUser to be nil in external CLI mode")
	}
}

func TestBuildClientOptionsWithLocalCLI(t *testing.T) {
	t.Parallel()

	service := New(config.Config{
		CopilotCLIPath:  "/usr/local/bin/copilot",
		CopilotLogLevel: "debug",
	})

	options := service.buildClientOptions("gho_user_token")

	if options.CLIPath != "/usr/local/bin/copilot" {
		t.Fatalf("unexpected CLIPath: %q", options.CLIPath)
	}
	if options.GitHubToken != "gho_user_token" {
		t.Fatalf("unexpected GitHubToken: %q", options.GitHubToken)
	}
	if options.UseLoggedInUser == nil || *options.UseLoggedInUser {
		t.Fatal("expected UseLoggedInUser=false in local CLI mode")
	}
}

func TestBuildClientOptionsWithEmbeddedCLI(t *testing.T) {
	t.Parallel()

	service := New(config.Config{
		CopilotLogLevel: "error",
	})

	options := service.buildClientOptions("gho_user_token")

	if options.CLIUrl != "" {
		t.Fatalf("expected CLIUrl to be empty, got %q", options.CLIUrl)
	}
	if options.CLIPath != "" {
		t.Fatalf("expected CLIPath to be empty, got %q", options.CLIPath)
	}
	if options.GitHubToken != "gho_user_token" {
		t.Fatalf("unexpected GitHubToken: %q", options.GitHubToken)
	}
	if options.UseLoggedInUser == nil || *options.UseLoggedInUser {
		t.Fatal("expected UseLoggedInUser=false in embedded CLI mode")
	}
}
