// main.go — CLI: demo | explore <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	var args []string
	skip := false
	for _, x := range os.Args[1:] {
		if skip {
			skip = false
			continue
		}
		if x == "--lang" {
			skip = true
			continue
		}
		args = append(args, x)
	}
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1328", Versao)
	case "demo":
		out, _ := json.MarshalIndent(Demo(), "", "  ")
		fmt.Println(string(out))
	case "explore":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: explore <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var input Input
		if err := json.Unmarshal(data, &input); err != nil {
			fail(err)
		}
		result, err := Explore(input)
		if err != nil {
			fail(err)
		}
		out, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(ChartSVG()), 0o644); err != nil {
				fail(err)
			}
		} else {
			fmt.Print(ChartSVG())
		}
	case "serve":
		if err := Serve(); err != nil {
			fail(err)
		}
	case "help", "--help", "-h":
		fmt.Println("ARA 1328 · Traditional Music Explorer " + Versao + "\nUsage: demo | explore exemplo/items.json | grafico [out.svg] | serve | --version")
	default:
		fail(fmt.Errorf("unknown command %s", cmd))
	}
}
