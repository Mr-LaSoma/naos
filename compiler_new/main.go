package main

import (
	"log"

	"github.com/Mr-LaSoma/naos-scuola/cli"
)

func main() {
	if err := cli.Run(); err != nil {
		log.Fatalln(err)
	}
}
