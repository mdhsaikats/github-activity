package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type GitHubEvent struct {
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Repo      struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload struct {
		Action  string `json:"action"`
		Ref     string `json:"ref"`
		RefType string `json:"ref_type"`
		Commits []any  `json:"commits"`
		Issue   struct {
			Title string `json:"title"`
		} `json:"issue"`
		PullRequest struct {
			Title string `json:"title"`
		} `json:"pull_request"`
	} `json:"payload"`
}

func main() {

	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: Missing GitHub username.")
		fmt.Println("Usage: github-activity <username>")
		os.Exit(1)
	}

	username := args[0]
	apiURL := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating request: %v\n", err)
		os.Exit(1)
	}

	req.Header.Set("User-Agent", "github-activity-cli")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to GitHub API: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		fmt.Fprintf(os.Stderr, "Error: User '%s' not found on GitHub.\n", username)
		os.Exit(1)
	} else if resp.StatusCode == http.StatusForbidden {
		fmt.Fprintln(os.Stderr, "Error: API rate limit exceeded. Please try again later.")
		os.Exit(1)
	} else if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Error: Unexpected API response status: %s\n", resp.Status)
		os.Exit(1)
	}

	var events []GitHubEvent
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&events); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON response: %v\n", err)
		os.Exit(1)
	}

	if len(events) == 0 {
		fmt.Printf("No recent public activity found for user '%s'.\n", username)
		return
	}

	// 5. Format and display activity in the terminal
	fmt.Printf("\nRecent activity for %s:\n", username)
	fmt.Println("----------------------------------------")

	for _, event := range events {
		formatEvent(event)
	}
}

func formatEvent(e GitHubEvent) {
	repo := e.Repo.Name

	switch e.Type {
	case "PushEvent":
		count := len(e.Payload.Commits)
		if count == 0 {
			count = 1 // Fallback if commits array is omitted
		}
		commitWord := "commit"
		if count > 1 {
			commitWord = "commits"
		}
		fmt.Printf("- Pushed %d %s to %s\n", count, commitWord, repo)

	case "IssuesEvent":
		action := e.Payload.Action
		if action == "" {
			action = "interacted with an issue in"
		} else {
			action = fmt.Sprintf("%s an issue in", action)
		}
		fmt.Printf("- Successfully %s %s\n", action, repo)

	case "PullRequestEvent":
		action := e.Payload.Action
		fmt.Printf("- %s a pull request in %s\n", capitalize(action), repo)

	case "WatchEvent":
		fmt.Printf("- Starred %s\n", repo)

	case "CreateEvent":
		refType := e.Payload.RefType
		if refType == "repository" {
			fmt.Printf("- Created a new repository %s\n", repo)
		} else {
			fmt.Printf("- Created %s %s in %s\n", refType, e.Payload.Ref, repo)
		}

	case "ForkEvent":
		fmt.Printf("- Forked %s\n", repo)

	case "PublicEvent":
		fmt.Printf("- Made %s public\n", repo)

	default:
		// Gracefully handle less common event types
		readableType := humanizeEventType(e.Type)
		fmt.Printf("- %s in %s\n", readableType, repo)
	}
}

func capitalize(s string) string {
	if len(s) == 0 {
		return ""
	}
	runes := []rune(s)
	if runes[0] >= 'a' && runes[0] <= 'z' {
		runes[0] -= 32
	}
	stringVal := string(runes)
	if stringVal == "Opened" {
		return "Opened a new"
	}
	return stringVal
}

// Helper function to strip "Event" suffix for fallback logging
func humanizeEventType(eventType string) string {
	if len(eventType) > 5 && eventType[len(eventType)-5:] == "Event" {
		return eventType[:len(eventType)-5]
	}
	return eventType
}
