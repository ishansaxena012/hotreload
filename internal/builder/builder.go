package builder

import (
	"context"
	"log"
	"os"
	"os/exec"
	"runtime"
	"time"
)

type Builder struct {
	buildCmd string
}

func New(buildCmd string) *Builder {
	return &Builder{
		buildCmd: buildCmd,
	}
}

func (b *Builder) Build(ctx context.Context) error {

	log.Println("Running build command:", b.buildCmd)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", b.buildCmd)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", b.buildCmd)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()

	err := cmd.Run()
	duration := time.Since(start)

	if err != nil {
		log.Println("Build failed:", err)
		return err
	}

	log.Printf("Build succeeded in %s\n", duration)

	return nil
}
