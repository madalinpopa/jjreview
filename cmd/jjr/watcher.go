package main

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/jj"
	"github.com/madalinpopa/jjreview/internal/tui"
	"github.com/madalinpopa/jjreview/internal/watch"
)

type repoWatcher struct {
	ctx  context.Context
	list func(root string) func(context.Context) ([]string, error)
	send func(tea.Msg)
	mu   sync.Mutex
	stop context.CancelFunc
}

func (w *repoWatcher) watch(root string) tui.WatchedMsg {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stop != nil {
		w.stop()
	}
	ctx, stop := context.WithCancel(w.ctx)
	w.stop = stop
	return tui.WatchedMsg{
		Files:      w.forward(ctx, root, w.list(root), tui.FilesChangedMsg{}),
		Operations: w.watchOperations(ctx, root),
	}
}

func (w *repoWatcher) watchOperations(ctx context.Context, root string) error {
	heads, err := jj.OperationHeads(root)
	if err != nil {
		return err
	}
	none := func(context.Context) ([]string, error) { return nil, nil }
	return w.forward(ctx, heads, none, tui.OperationsChangedMsg{})
}

func (w *repoWatcher) forward(ctx context.Context, dir string, list func(context.Context) ([]string, error), msg tea.Msg) error {
	watcher, err := watch.New(ctx, dir, watchDelay, list)
	if err != nil {
		return err
	}
	go func() {
		for range watcher.Changes() {
			w.send(msg)
		}
	}()
	return nil
}
