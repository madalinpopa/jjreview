package jj

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
)

const workspaceTemplate = `"{\"name\":" ++ json(name) ++ ",\"root\":" ++ json(root) ++ ",\"change_id\":" ++ json(target.change_id()) ++ ",\"description\":" ++ json(target.description()) ++ ",\"current\":" ++ json(self.current_workspace()) ++ "}\n"`

type Workspace struct {
	Name        string
	Root        string
	ChangeID    string
	Description string
	Current     bool
}

type workspaceJSON struct {
	Name        string `json:"name"`
	Root        string `json:"root"`
	ChangeID    string `json:"change_id"`
	Description string `json:"description"`
	Current     bool   `json:"current"`
}

func (c Client) Workspaces(ctx context.Context) ([]Workspace, error) {
	out, err := c.run(ctx, "workspace", "list", "--ignore-working-copy", "-T", workspaceTemplate)
	if err != nil {
		return nil, err
	}
	var workspaces []Workspace
	dec := jsontext.NewDecoder(bytes.NewReader(out))
	for {
		var w workspaceJSON
		err := json.UnmarshalDecode(dec, &w)
		if errors.Is(err, io.EOF) {
			return workspaces, nil
		}
		if err != nil {
			return nil, fmt.Errorf("jj workspace list: decode output: %w", err)
		}
		workspaces = append(workspaces, Workspace(w))
	}
}

func (c Client) At(dir string) Client {
	c.dir = dir
	return c
}
