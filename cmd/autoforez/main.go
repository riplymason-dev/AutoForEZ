// AUTOFOREZ — нарезка и выравнивание фотографий со сканов.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"autoforez/core"
	"autoforez/internal/platform"
	"autoforez/internal/server"
)

func main() {
	cli := flag.Bool("cli", false, "консольный режим: autoforez -cli <папка_сканов> [папка_результата]")
	noWindow := flag.Bool("no-window", false, "не открывать окно, только вывести адрес")
	flag.Parse()

	if *cli {
		runCLI(flag.Args())
		return
	}
	srv, err := server.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "не удалось запустить:", err)
		os.Exit(1)
	}
	fmt.Println("AUTOFOREZ_URL=" + srv.URL())
	wait := !*noWindow
	if wait {
		cache, _ := os.UserCacheDir()
		if err := platform.LaunchWindow(srv.URL(), filepath.Join(cache, "AUTOFOREZ", "window")); err != nil {
			fmt.Println("Откройте в браузере:", srv.URL())
			wait = false
		}
	}
	if err := srv.Serve(wait); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func runCLI(args []string) {
	if len(args) == 0 {
		fmt.Println("использование: autoforez -cli <папка_сканов> [папка_результата]")
		return
	}
	out := filepath.Join(args[0], "AUTOFOREZ")
	if len(args) > 1 {
		out = args[1]
	}
	os.MkdirAll(out, 0o755)
	P := core.DefaultParams()
	ents, _ := os.ReadDir(args[0])
	total := 0
	for _, e := range ents {
		p := filepath.Join(args[0], e.Name())
		if e.IsDir() || !core.IsImage(p) {
			continue
		}
		img, err := core.Load(p)
		if err != nil {
			fmt.Println(e.Name()+":", err)
			continue
		}
		d := core.Detect(img, P)
		stem := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		for i, q := range d.Quads {
			core.Save(core.Extract(img, q, d, P), filepath.Join(out, fmt.Sprintf("%s_%02d.jpg", stem, i+1)), P.Quality)
		}
		total += len(d.Quads)
		fmt.Printf("%s: %d\n", e.Name(), len(d.Quads))
	}
	fmt.Println("Всего фото:", total)
}
