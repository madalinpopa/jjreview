package jj

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (c Client) CurrentOperation(ctx context.Context) (string, error) {
	return c.latestOperation(ctx, "--ignore-working-copy")
}

func (c Client) SnapshotOperation(ctx context.Context) (string, error) {
	return c.latestOperation(ctx)
}

func (c Client) latestOperation(ctx context.Context, flags ...string) (string, error) {
	args := append([]string{"operation", "log"}, flags...)
	out, err := c.run(ctx, append(args, "--no-graph", "--limit=1", "--config", "ui.log-word-wrap=false", "-T", "id")...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func OperationHeads(root string) (string, error) {
	dir := filepath.Join(root, ".jj")
	repo := filepath.Join(dir, "repo")
	info, err := os.Stat(repo)
	if err != nil {
		return "", fmt.Errorf("find jj repo: %w", err)
	}
	if !info.IsDir() {
		target, err := os.ReadFile(repo) //nolint:gosec
		if err != nil {
			return "", fmt.Errorf("find jj repo: %w", err)
		}
		repo = strings.TrimSpace(string(target))
		if !filepath.IsAbs(repo) {
			repo = filepath.Join(dir, repo)
		}
	}
	return filepath.Join(repo, "op_heads", "heads"), nil
}
