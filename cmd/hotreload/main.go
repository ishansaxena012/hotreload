package main

import (
	"fmt"
	"log"

	"github.com/ishan/hotreload/internal/cli"
	"github.com/ishan/hotreload/internal/watcher"
)

func main() {

	config := cli.ParseFlags()

	fmt.Println("Starting HotReload")

	w, err := watcher.New(config.Root)
	if err != nil {
		log.Fatal(err)
	}

	err = w.Start(config.BuildCmd, config.ExecCmd)
	if err != nil {
		log.Fatal(err)
	}

	select {}
}
