package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) != 1 {
		fmt.Println("not enough arguments or too many")
		os.Exit(1)
	}

	username := args[0]

	events, err := fetchEvents(username)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	for _, e := range events {
		fmt.Println("- " + describe(e))
	}
}

type Event struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload Payload `json:"payload"`
}

type Payload struct {
	Action  string `json:"action"`   // opened, started, created...
	RefType string `json:"ref_type"` // для CreateEvent: repository/branch/tag
	Commits []struct {
		Message string `json:"message"`
	} `json:"commits"`
	Issue struct {
		Title string `json:"title"`
	} `json:"issue"`
}

func fetchEvents(username string) ([]Event, error) {
	resp, err := http.Get("https://api.github.com/users/" + username + "/events")

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("Пользователь не найден")
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Github вернул статус ошибки")
	}

	var events []Event
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("Не удалось распарсить json")
	}

	return events, nil
}

func describe(e Event) string {
	repo := e.Repo.Name
	switch e.Type {
	case "PushEvent":
		return fmt.Sprintf("Pushed %d commit(s) to %s", len(e.Payload.Commits), repo)
	case "IssuesEvent":
		return fmt.Sprintf("%s an issue in %s", capitalize(e.Payload.Action), repo)
	case "WatchEvent":
		return fmt.Sprintf("Starred %s", repo)
	case "ForkEvent":
		return fmt.Sprintf("Forked %s", repo)
	case "CreateEvent":
		return fmt.Sprintf("Created %s in %s", e.Payload.RefType, repo)
	case "PullRequestEvent":
		return fmt.Sprintf("%s a pull request in %s", capitalize(e.Payload.Action), repo)
	default:
		return fmt.Sprintf("%s in %s", e.Type, repo) // неизвестный тип
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-32) + s[1:] // для ASCII-слов вроде "opened"
}
