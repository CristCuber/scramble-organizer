package main

import (
	"flag"
	"fmt"
	"os"

	"scramble-organizer/organizer"
	"scramble-organizer/web"
)

func main() {
	cli := flag.Bool("cli", false, "run in the terminal instead of opening the web page")
	zipPath := flag.String("zip", "", "with -cli: scramble zip (default: \"<competition name>.zip\" next to the program)")
	port := flag.Int("port", 8080, "port for the local web page")
	noBrowser := flag.Bool("no-browser", false, "do not open the web page automatically")
	flag.Parse()

	if err := run(*cli, *zipPath, *port, !*noBrowser); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func run(cli bool, zipPath string, port int, openBrowser bool) error {
	if cli {
		return organizer.RunCLI(zipPath)
	}

	return web.Serve(port, openBrowser)
}
