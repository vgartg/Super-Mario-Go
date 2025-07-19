// Command levelc compiles levels/ascii/*.txt into the JSON files the game loads.
//
//	go run ./tools/levelc            compile everything
//	go run ./tools/levelc 1-1 9-2    only the named levels
//	go run ./tools/levelc -r 1-1     the other way round, JSON to ASCII
package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"mario/internal/level"
)

func main() {
	reverse := flag.Bool("r", false, "write ASCII from JSON")
	dir := flag.String("dir", "levels", "levels directory")
	flag.Parse()
	src, ext := filepath.Join(*dir, "ascii"), ".txt"
	if *reverse {
		src, ext = *dir, ".json"
	}
	files, err := filepath.Glob(filepath.Join(src, "world_*"+ext))
	if err != nil {
		log.Fatal(err)
	}
	want := map[string]bool{}
	for _, a := range flag.Args() {
		want["world_"+strings.ReplaceAll(a, "-", "_")] = true
	}
	n := 0
	for _, f := range files {
		base := strings.TrimSuffix(filepath.Base(f), ext)
		if len(want) > 0 && !want[base] {
			continue
		}
		if *reverse {
			err = toASCII(f, filepath.Join(*dir, "ascii", base+".txt"))
		} else {
			err = toJSON(f, filepath.Join(*dir, base+".json"))
		}
		if err != nil {
			log.Fatalf("%s: %v", f, err)
		}
		n++
	}
	fmt.Println(n, "levels written")
}

func toJSON(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	l, err := level.ParseASCII(bytes.NewReader(b))
	if err != nil {
		return err
	}
	out, err := l.Encode()
	if err != nil {
		return err
	}
	return os.WriteFile(to, out, 0o644)
}

func toASCII(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	l, err := level.Decode(b)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	if err := l.WriteASCII(&out); err != nil {
		return err
	}
	return os.WriteFile(to, out.Bytes(), 0o644)
}
