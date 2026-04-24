package copilotapp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"slices"
	"strings"

	copilot "github.com/github/copilot-sdk/go"

	"propertysnapshot/internal/config"
	"propertysnapshot/internal/geocode"
	"propertysnapshot/internal/report"
)

type Service struct {
	cfg config.Config
}

func New(cfg config.Config) *Service {
	return &Service{cfg: cfg}
}

func (s *Service) GeneratePropertySnapshot(ctx context.Context, githubToken string, location geocode.Result) (*report.MarkdownReport, string, error) {
	client := copilot.NewClient(s.buildClientOptions(githubToken))
	if err := client.Start(ctx); err != nil {
		return nil, "", fmt.Errorf("start copilot client: %w", err)
	}
	defer client.Stop()

	model, err := s.resolveModel(ctx, client)
	if err != nil {
		return nil, "", err
	}

	toolCapture := &toolResultCapture{}
	mlitServerDir := filepath.Dir(s.cfg.MLITServerPath)
	mlitProjectDir := filepath.Dir(mlitServerDir)
	session, err := client.CreateSession(ctx, &copilot.SessionConfig{
		ClientName:          "property-snapshot-demo",
		Model:               model,
		AvailableTools:      []string{"mlit-geospatial-mcp/get_multi_api"},
		OnPermissionRequest: copilot.PermissionHandler.ApproveAll,
		Hooks: &copilot.SessionHooks{
			OnPostToolUse: toolCapture.handlePostToolUse,
		},
		CustomAgents: []copilot.CustomAgentConfig{
			{
				Name:        "property_snapshot",
				DisplayName: "Property Snapshot Analyst",
				Description: "Creates a concise pre-purchase property report for residential addresses in Japan.",
				Prompt:      report.AgentPrompt(),
				Tools:       []string{"mlit-geospatial-mcp/get_multi_api"},
			},
		},
		Agent: "property_snapshot",
		MCPServers: map[string]copilot.MCPServerConfig{
			"mlit-geospatial-mcp": {
				"type":    "local",
				"command": s.cfg.MLITPythonPath,
				"args":    []string{s.cfg.MLITServerPath},
				"cwd":     mlitProjectDir,
				"env": map[string]string{
					"LIBRARY_API_KEY":  s.cfg.MLITAPIKey,
					"PYTHONPATH":       mlitServerDir,
					"PYTHONUNBUFFERED": "1",
					"LOG_LEVEL":        s.cfg.MLITLogLevel,
				},
				"tools":   []string{"get_multi_api"},
				"timeout": int(s.cfg.MLITTimeout.Milliseconds()),
			},
		},
	})
	if err != nil {
		return nil, "", fmt.Errorf("create copilot session: %w", err)
	}
	defer session.Disconnect()

	response, err := session.SendAndWait(ctx, copilot.MessageOptions{
		Prompt: report.UserPrompt(location.Query, location.ResolvedAddress, location.Lat, location.Lon),
	})
	if err != nil {
		return nil, "", fmt.Errorf("send prompt to copilot session: %w", err)
	}

	message, ok := response.Data.(*copilot.AssistantMessageData)
	if !ok {
		return nil, "", fmt.Errorf("unexpected response type %T", response.Data)
	}

	if s.cfg.CopilotLogRaw {
		log.Printf("copilot raw response for %q:\n%s", location.Query, message.Content)
	}

	parsed, err := parseMarkdownReport(message.Content, location)
	if err != nil {
		log.Printf("failed to parse copilot response for %q: %v\nraw assistant output:\n%s", location.Query, err, message.Content)
		if toolCapture.raw != "" {
			log.Printf("captured raw tool output for %q:\n%s", location.Query, toolCapture.raw)
		}
		return nil, message.Content, err
	}

	if appendix := strings.TrimSpace(toolCapture.appendix); appendix != "" && !strings.Contains(parsed.Markdown, "## 取得できた主なデータ") {
		parsed.Markdown = strings.TrimSpace(parsed.Markdown + "\n\n" + appendix)
	}

	return parsed, message.Content, nil
}

func (s *Service) buildClientOptions(githubToken string) *copilot.ClientOptions {
	clientOptions := &copilot.ClientOptions{
		LogLevel: s.cfg.CopilotLogLevel,
	}
	if s.cfg.CopilotCLIURL != "" {
		clientOptions.CLIUrl = s.cfg.CopilotCLIURL
		return clientOptions
	}

	clientOptions.GitHubToken = githubToken
	clientOptions.UseLoggedInUser = copilot.Bool(false)
	if s.cfg.CopilotCLIPath != "" {
		clientOptions.CLIPath = s.cfg.CopilotCLIPath
	}
	return clientOptions
}

func (s *Service) resolveModel(ctx context.Context, client *copilot.Client) (string, error) {
	models, err := client.ListModels(ctx)
	if err != nil {
		return s.cfg.CopilotModel, nil
	}

	selected, err := selectModel(s.cfg.CopilotModel, s.cfg.CopilotFallbacks, models)
	if err != nil {
		return "", fmt.Errorf("resolve copilot model: %w", err)
	}
	return selected, nil
}

func selectModel(primary string, fallbacks []string, models []copilot.ModelInfo) (string, error) {
	if len(models) == 0 {
		return "", errors.New("no models available for this account")
	}

	available := make([]string, 0, len(models))
	seen := make(map[string]struct{}, len(models))
	for _, model := range models {
		if model.ID == "" {
			continue
		}
		if _, ok := seen[model.ID]; ok {
			continue
		}
		seen[model.ID] = struct{}{}
		available = append(available, model.ID)
	}
	if len(available) == 0 {
		return "", errors.New("model listing returned no usable IDs")
	}

	preferred := make([]string, 0, 1+len(fallbacks))
	if primary != "" {
		preferred = append(preferred, primary)
	}
	preferred = append(preferred, fallbacks...)

	used := make(map[string]struct{}, len(preferred))
	for _, candidate := range preferred {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if _, ok := used[candidate]; ok {
			continue
		}
		used[candidate] = struct{}{}
		if slices.Contains(available, candidate) {
			return candidate, nil
		}
	}

	return available[0], nil
}

func parseMarkdownReport(raw string, location geocode.Result) (*report.MarkdownReport, error) {
	markdown := extractMarkdown(raw)
	result := report.MarkdownReport{
		Address:         location.Query,
		ResolvedAddress: location.ResolvedAddress,
		Coordinates: report.Coordinates{
			Lat: location.Lat,
			Lon: location.Lon,
		},
		Markdown: markdown,
	}

	result.Normalize()
	if err := result.Validate(); err != nil {
		return nil, err
	}

	return &result, nil
}

func extractMarkdown(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```markdown")
		trimmed = strings.TrimPrefix(trimmed, "```md")
		trimmed = strings.TrimPrefix(trimmed, "```text")
		trimmed = strings.TrimPrefix(trimmed, "```")
		trimmed = strings.TrimSuffix(trimmed, "```")
		trimmed = strings.TrimSpace(trimmed)
	}

	return trimmed
}

type toolResultCapture struct {
	raw      string
	appendix string
}

func (c *toolResultCapture) handlePostToolUse(input copilot.PostToolUseHookInput, _ copilot.HookInvocation) (*copilot.PostToolUseHookOutput, error) {
	insights := extractToolInsights(input.ToolResult)
	if insights.Raw != "" {
		c.raw = insights.Raw
	}
	if insights.Appendix != "" {
		c.appendix = insights.Appendix
	}
	if insights.Summary == "" {
		return nil, nil
	}

	return &copilot.PostToolUseHookOutput{
		AdditionalContext: insights.Summary,
	}, nil
}

func stringifyToolResult(toolResult any) string {
	switch typed := toolResult.(type) {
	case string:
		return strings.TrimSpace(typed)
	case []byte:
		return strings.TrimSpace(string(typed))
	default:
		buf, err := json.Marshal(typed)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(buf))
	}
}
