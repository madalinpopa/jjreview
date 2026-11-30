package watch

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	fs      *fsnotify.Watcher
	dir     string
	delay   time.Duration
	list    func(context.Context) ([]string, error)
	dirs    map[string]bool
	changes chan struct{}
}

func New(ctx context.Context, dir string, delay time.Duration, list func(context.Context) ([]string, error)) (*Watcher, error) {
	fs, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("watch %s: %w", dir, err)
	}
	w := &Watcher{fs: fs, dir: dir, delay: delay, list: list, dirs: map[string]bool{}, changes: make(chan struct{}, 1)}
	if err := w.start(ctx); err != nil {
		return nil, fmt.Errorf("watch %s: %w", dir, err)
	}
	go w.run(ctx)
	return w, nil
}

func (w *Watcher) Changes() <-chan struct{} {
	return w.changes
}

func (w *Watcher) start(ctx context.Context) error {
	if err := w.fs.Add(w.dir); err != nil {
		return w.fail(err)
	}
	w.dirs[w.dir] = true
	if err := w.sync(ctx); err != nil {
		return w.fail(err)
	}
	return nil
}

func (w *Watcher) fail(err error) error {
	if closeErr := w.fs.Close(); closeErr != nil {
		return fmt.Errorf("%w (close: %w)", err, closeErr)
	}
	return err
}

func (w *Watcher) run(ctx context.Context) {
	defer close(w.changes)
	defer w.fs.Close() //nolint:errcheck
	var fire <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.fs.Events:
			if !ok {
				return
			}
			if w.handle(ev) {
				fire = time.After(w.delay)
			}
		case err, ok := <-w.fs.Errors:
			if !ok {
				return
			}
			if err != nil {
				fire = time.After(w.delay)
			}
		case <-fire:
			fire = nil
			w.notify(ctx)
		}
	}
}

func (w *Watcher) handle(ev fsnotify.Event) bool {
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		delete(w.dirs, ev.Name)
	}
	return w.relevant(ev)
}

func (w *Watcher) notify(ctx context.Context) {
	w.sync(ctx) //nolint:errcheck
	select {
	case w.changes <- struct{}{}:
	default:
	}
}

func (w *Watcher) relevant(ev fsnotify.Event) bool {
	if ev.Op == fsnotify.Chmod {
		return false
	}
	rel, err := filepath.Rel(w.dir, ev.Name)
	if err != nil {
		return false
	}
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	return first != ".jj" && first != ".git"
}

func (w *Watcher) sync(ctx context.Context) error {
	files, err := w.list(ctx)
	if err != nil {
		return fmt.Errorf("list tracked files: %w", err)
	}
	want := map[string]bool{w.dir: true}
	for _, f := range files {
		for d := filepath.Dir(f); d != "." && d != string(filepath.Separator); d = filepath.Dir(d) {
			want[filepath.Join(w.dir, d)] = true
		}
	}
	for d := range w.dirs {
		if !want[d] {
			w.fs.Remove(d) //nolint:errcheck
			delete(w.dirs, d)
		}
	}
	for d := range want {
		if !w.dirs[d] && w.fs.Add(d) == nil {
			w.dirs[d] = true
		}
	}
	return nil
}
