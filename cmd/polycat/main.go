package main

import (
	"log"
	"os"

	polycatcli "github.com/servusdei2018/polycat/internal/cli"

	"github.com/hashicorp/cli"
)

func main() {
	c := cli.NewCLI("polycat", "0.1.0")
	c.Args = os.Args[1:]

	ui := &cli.BasicUi{
		Reader:      os.Stdin,
		Writer:      os.Stdout,
		ErrorWriter: os.Stderr,
	}

	c.Commands = map[string]cli.CommandFactory{
		"listen": func() (cli.Command, error) {
			return &polycatcli.ListenCommand{
				UI: ui,
			}, nil
		},
	}

	exitStatus, err := c.Run()
	if err != nil {
		log.Println(err)
	}

	os.Exit(exitStatus)
}
