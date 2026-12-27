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
	backupPath := flag.String("backup", "", "with -cli: a second TNoodle zip with spare sets (optional)")
	port := flag.Int("port", 8080, "port for the local web page")
	noBrowser := flag.Bool("no-browser", false, "do not open the web page automatically")
	flag.Parse()

	if err := run(*cli, *zipPath, *backupPath, *port, !*noBrowser); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func run(cli bool, zipPath, backupPath string, port int, openBrowser bool) error {
	if cli {
		return organizer.RunCLI(zipPath, backupPath)
	}

	return web.Serve(port, openBrowser)
}
