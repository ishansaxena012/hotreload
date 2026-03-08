package process

import (
	"log"
	"os"
	"os/exec"
	"runtime"
)

type Manager struct {
	cmd     *exec.Cmd
	execCmd string
}

func New(execCmd string) *Manager {
	return &Manager{
		execCmd: execCmd,
	}
}

func (p *Manager) Start() error {

	log.Println("Starting server:", p.execCmd)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", p.execCmd)
	} else {
		cmd = exec.Command("sh", "-c", p.execCmd)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Start()
	if err != nil {
		return err
	}

	p.cmd = cmd

	// 🔥 wait for process in background
	go func() {
		cmd.Wait()
	}()

	return nil
}

func (p *Manager) Stop() {

	if p.cmd == nil || p.cmd.Process == nil {
		return
	}

	log.Println("Stopping server")

	err := p.cmd.Process.Kill()
	if err != nil {
		log.Println("Error stopping server:", err)
	}

	p.cmd = nil
}
