package main

import (
	"os"
	"strings"
	"testing"
)

// CODEOWNERS names the paths a person reviews. The drop-bot-review-requests
// workflow removes review requests so that dependency bumps do not page the
// owner. It must select those bots by login: an agent that opens pull requests
// is also a bot account, and a condition on the account type removes the
// owner's review request from its pull requests too.
func TestReviewRequestsAreDroppedForDependencyBotsOnly(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(".github/workflows/drop-bot-review-requests.yml")
	if err != nil {
		t.Fatal(err)
	}

	// Read the job condition only; comments may name anything.
	var condition []string
	inCondition := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trimmed, "#"):
			continue
		case strings.HasPrefix(trimmed, "if:"):
			inCondition = true
		case inCondition && strings.HasPrefix(trimmed, "runs-on:"):
			inCondition = false
		}
		if inCondition {
			condition = append(condition, trimmed)
		}
	}
	expr := strings.Join(condition, " ")
	if expr == "" {
		t.Fatal("the drop job has no condition: it would run for every pull request")
	}

	if strings.Contains(expr, "user.type") {
		t.Error("the condition selects by account type, which matches every bot account")
	}
	if !strings.Contains(expr, "user.login") {
		t.Error("the condition does not select authors by login")
	}
}
