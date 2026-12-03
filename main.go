package main

import (
	"embed"
	"io/fs"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/selfhost"
)

// public is the built frontend (run `npm run build` before `go build`), so
// the binary is all a server needs.
//
//go:embed all:public
var public embed.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "up" {
		files, _ := fs.Sub(public, "public")
		os.Exit(selfhost.Run(files, os.Args[2:], os.Stdout, os.Stderr))
	}
	laravel.Run(bootstrap.Options())
}
