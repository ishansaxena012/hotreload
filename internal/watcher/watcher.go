package watcher

import (
	"context"
	"log"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/ishan/hotreload/internal/builder"
	"github.com/ishan/hotreload/internal/debounce"
	"github.com/ishan/hotreload/internal/process"
)

type Watcher struct {
	fsWatcher *fsnotify.Watcher
	root      string
}

func New(root string) (*Watcher, error) {

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		fsWatcher: w,
		root:      root,
	}, nil
}

func (w *Watcher) Start(buildCmd string, execCmd string) error {

	log.Println("Running initial build")

	err := w.fsWatcher.Add(w.root)
	if err != nil {
		return err
	}

	debouncer := debounce.New(300 * time.Millisecond)

	buildManager := builder.New(buildCmd)
	processManager := process.New(execCmd)

	ctx := context.Background()

	// Initial build
	err = buildManager.Build(ctx)
	if err != nil {
		return err
	}

	err = processManager.Start()
	if err != nil {
		return err
	}

	go func() {
		for {
			select {

			case event := <-w.fsWatcher.Events:

				debouncer.Trigger(func() {

					log.Println("File change detected:", event.Name)

					err := buildManager.Build(ctx)
					if err != nil {
						return
					}

					processManager.Stop()
					processManager.Start()

				})

			case err := <-w.fsWatcher.Errors:
				log.Println("Watcher error:", err)

			}
		}
	}()

	return nil
}
