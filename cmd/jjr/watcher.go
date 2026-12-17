package main

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/madalinpopa/jjreview/internal/tui"
	"github.com/madalinpopa/jjreview/internal/watch"
)

type fileWatcher struct {
	ctx  context.Context
	list func(root string) func(context.Context) ([]string, error)
	send func(tea.Msg)
	mu   sync.Mutex
	stop context.CancelFunc
}

func (w *fileWatcher) watch(root string) error {
	ctx, stop := context.WithCancel(w.ctx)
	files, err := watch.New(ctx, root, watchDelay, w.list(root))
	if err != nil {
		stop()
		return err
	}
	w.mu.Lock()
	if w.stop != nil {
		w.stop()
	}
	w.stop = stop
	w.mu.Unlock()
	go func() {
		for range files.Changes() {
			w.send(tui.FilesChangedMsg{})
		}
	}()
	return nil
}
