package services

import (
	"context"
	"fmt"

	"github.com/google/go-github/v57/github"
)

// GitHubPRClient creates branches, commits files, and opens PRs via the GitHub API.
type GitHubPRClient struct {
	client *github.Client
	org    string
	repo   string
}

// NewGitHubPRClient creates a GitHubPRClient.
func NewGitHubPRClient(client *github.Client, org, repo string) *GitHubPRClient {
	return &GitHubPRClient{client: client, org: org, repo: repo}
}

// CreateBranch creates a new branch from the default branch HEAD.
func (g *GitHubPRClient) CreateBranch(ctx context.Context, branchName string) error {
	ref, _, err := g.client.Git.GetRef(ctx, g.org, g.repo, "refs/heads/main")
	if err != nil {
		return fmt.Errorf("get main ref: %w", err)
	}

	newRef := &github.Reference{
		Ref:    github.String("refs/heads/" + branchName),
		Object: ref.Object,
	}
	_, _, err = g.client.Git.CreateRef(ctx, g.org, g.repo, newRef)
	if err != nil {
		return fmt.Errorf("create branch: %w", err)
	}
	return nil
}

// CommitFile creates or updates a file on the given branch.
func (g *GitHubPRClient) CommitFile(ctx context.Context, branch, path, message, content string) error {
	opts := &github.RepositoryContentFileOptions{
		Message: github.String(message),
		Content: []byte(content),
		Branch:  github.String(branch),
	}

	// Check if file exists to get its SHA for update
	existing, _, _, err := g.client.Repositories.GetContents(ctx, g.org, g.repo, path, &github.RepositoryContentGetOptions{Ref: branch})
	if err == nil && existing != nil {
		opts.SHA = existing.SHA
	}

	_, _, err = g.client.Repositories.CreateFile(ctx, g.org, g.repo, path, opts)
	if err != nil {
		return fmt.Errorf("commit file: %w", err)
	}
	return nil
}

// CreatePR opens a pull request from the given branch to main.
func (g *GitHubPRClient) CreatePR(ctx context.Context, branch, title, body string) (string, error) {
	pr, _, err := g.client.PullRequests.Create(ctx, g.org, g.repo, &github.NewPullRequest{
		Title: github.String(title),
		Head:  github.String(branch),
		Base:  github.String("main"),
		Body:  github.String(body),
	})
	if err != nil {
		return "", fmt.Errorf("create PR: %w", err)
	}
	return pr.GetHTMLURL(), nil
}
