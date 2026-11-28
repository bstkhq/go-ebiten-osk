// Command demo shows the on-screen keyboard in three kinds of field.
package main

import (
	"flag"
	"log"

	"github.com/bstkhq/go-ebiten-osk/examples/demo/internal/demo"
)

func main() {
	useHook := flag.Bool("hook", false, "read the on-screen keys through Ebitengine")
	flag.Parse()
	if err := demo.Run(*useHook); err != nil {
		log.Fatal(err)
	}
}
