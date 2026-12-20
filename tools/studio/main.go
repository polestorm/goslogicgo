// Command studio is an editor of a slogic program: its windows (sform files), their scripts and the program
// file, with a live preview of the form being edited, problems as you type and the running program.
//
//	studio [-addr HOST:PORT] DIR
//
// It serves the local machine only and writes files in DIR when the author saves.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8779", "address to listen on; the studio answers the local machine only")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: studio [-addr HOST:PORT] DIR")
		os.Exit(2)
	}
	dir := flag.Arg(0)
	// katalog, którego jeszcze nie ma, to nowy program: powstaje pusty, a pierwsze okno tworzy się w edytorze
	if info, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.Mkdir(dir, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("created the directory %s for a new program\n", dir)
	} else if err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "%s is not a directory\n", dir)
		os.Exit(1)
	}
	fmt.Printf("http://%s/\n", *addr)
	if err := http.ListenAndServe(*addr, newStudio(dir).handler()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
