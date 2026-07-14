package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/render"
	_ "github.com/Alan/SoftwareCompiler/internal/render/laravel"
	_ "github.com/Alan/SoftwareCompiler/internal/render/vue"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "compile":
		input := "examples/crm"
		output := "output"
		templates := "templates"
		backend := "laravel"
		frontend := "vue-tdesign"
		args := os.Args[2:]
		for i := 0; i < len(args); i++ {
			switch args[i] {
			case "-o", "--output":
				if i+1 >= len(args) {
					fatal("-o requires a path")
				}
				output = args[i+1]
				i++
			case "-templates", "--templates":
				if i+1 >= len(args) {
					fatal("-templates requires a path")
				}
				templates = args[i+1]
				i++
			case "--backend":
				if i+1 >= len(args) {
					fatal("--backend requires a name")
				}
				backend = args[i+1]
				i++
			case "--frontend":
				if i+1 >= len(args) {
					fatal("--frontend requires a name")
				}
				frontend = args[i+1]
				i++
			default:
				if strings.HasPrefix(args[i], "-") {
					fatal("unknown flag: %s", args[i])
				}
				input = args[i]
			}
		}
		res, err := compile.Run(compile.Options{
			InputDir:       input,
			OutputDir:      output,
			TemplatesDir:   templates,
			BackendTarget:  backend,
			FrontendTarget: frontend,
		})
		if err != nil {
			fatal("compile failed: %v", err)
		}
		fmt.Printf("compiled %s → %s\n", input, output)
		fmt.Printf("  entities:  %d\n", len(res.Business.Entities))
		fmt.Printf("  tables:    %d\n", len(res.Backend.Schema.Tables))
		fmt.Printf("  pages:     %d\n", len(res.Frontend.Pages))
		fmt.Printf("  backend:   %s\n", res.Backend.Target)
		fmt.Printf("  frontend:  %s\n", res.Frontend.Target)
	case "help", "-h", "--help":
		usage()
	default:
		fatal("unknown command: %s", os.Args[1])
	}
}

func usage() {
	backends := strings.Join(render.BackendNames(), ", ")
	frontends := strings.Join(render.FrontendNames(), ", ")
	fmt.Fprintf(os.Stderr, `scc — Software Compiler CLI (MVP)

Usage:
  scc compile [input-dir] [-o output-dir] [-templates templates-dir]
              [--backend name] [--frontend name]

Flags:
  --backend   Backend target (default: laravel; available: %s)
  --frontend  Frontend target (default: vue-tdesign; available: %s)

Examples:
  scc compile examples/crm -o output
  scc compile examples/crm -o output --backend laravel --frontend vue-tdesign
`, backends, frontends)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
