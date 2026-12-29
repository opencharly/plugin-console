// Command serve is the plugin process: it serves the method table on the descriptors core hands it
// (D-PROTO-2). Direct invocation refuses, because the plugin has no CLI of its own.
package main

import (
	"fmt"
	"os"

	console "github.com/opencharly/plugin-console"
	"github.com/opencharly/spec/transport"
)

func main() {
	transport.Main(console.NewServer(), func([]string) int {
		fmt.Fprintln(os.Stderr, "charly console runs through charly: the plugin has no command of its own")
		return 2
	})
}
