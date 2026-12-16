// Package sandbox calls the tools of the Major app sandbox a command runs in, over the pod's local tool endpoint.
package sandbox

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/major-technology/cli/errors"
)

// ToolsURLEnv names the app sandbox pod's tool endpoint. Only an app sandbox shell sets it.
const ToolsURLEnv = "MAJOR_SANDBOX_TOOLS_URL"

type ToolContent struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

type ToolResult struct {
	Content []ToolContent `json:"content"`
	IsError bool          `json:"isError"`
}

// CallTool runs the sandbox tool name with args and returns its result; a result the tool marks as an error is
// returned as one.
func CallTool(name string, args map[string]any) (*ToolResult, error) {
	toolsURL := os.Getenv(ToolsURLEnv)
	if toolsURL == "" {
		return nil, &errors.CLIError{
			Title:      "This command runs only inside a Major sandbox",
			Suggestion: "Start the app's sandbox, then run this command in its shell.",
		}
	}

	body, err := json.Marshal(args)
	if err != nil {
		return nil, errors.WrapError("failed to encode the tool arguments", err)
	}

	resp, err := http.Post(toolsURL+name, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, errors.WrapError("failed to reach the sandbox", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &errors.CLIError{Title: fmt.Sprintf("the sandbox answered HTTP %d", resp.StatusCode)}
	}

	var result ToolResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, errors.WrapError("failed to read the tool result", err)
	}

	if result.IsError {
		var texts []string
		for _, c := range result.Content {
			if c.Type == "text" {
				texts = append(texts, c.Text)
			}
		}

		return nil, &errors.CLIError{Title: strings.Join(texts, "\n")}
	}

	return &result, nil
}
