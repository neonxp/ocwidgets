// Command ocwidgets is an interactive chat widgets MCP server (MCP Apps).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"gitrepo.ru/neonxp/ocwidgets/internal/server"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "v0.1.0"

func main() {
	saas := flag.Bool("saas", false, "shared-host mode: local files and private networks are forbidden")
	ver := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *ver {
		fmt.Println("ocwidgets", version)
		return
	}
	log.SetFlags(0)
	log.SetPrefix("ocwidgets: ")
	server.SaaS = *saas
	if err := server.New(version).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
