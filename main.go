package main

import (
	"os"

	"github.com/neko233-com/acdesktop/internal/cli"
	"github.com/neko233-com/acdesktop/internal/gui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "gui" {
		gui.Run(os.Args[2:])
		return
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout))
}
