package cli

import "flag"

type Config struct {
	Root     string
	BuildCmd string
	ExecCmd  string
}

func ParseFlags() Config {

	root := flag.String("root", ".", "root directory to watch")
	build := flag.String("build", "", "build command")
	exec := flag.String("exec", "", "run command")

	flag.Parse()

	return Config{
		Root:     *root,
		BuildCmd: *build,
		ExecCmd:  *exec,
	}
}
