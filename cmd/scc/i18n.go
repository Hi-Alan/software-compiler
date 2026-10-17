package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Alan/SoftwareCompiler/internal/compile"
	"github.com/Alan/SoftwareCompiler/internal/i18n"
	render2 "github.com/Alan/SoftwareCompiler/internal/render/v2"
	"github.com/Alan/SoftwareCompiler/internal/tir"
)

// runI18N implements `scc i18n scaffold` (RFC-0007 §11.2, S6b-B).
//
// Scaffold is the ONLY writer of the input corpus. Compile and validate never
// touch the input directory — the sc-mini `.source` lock is deliberately not
// carried over — so seeding has to be an explicit action.
//
// The seed is once-only: an existing file is preserved byte for byte, because
// it holds translations a person wrote. That is the whole of the "once"
// semantics sc-mini's scaffold had, and it is the same S2b writer contract the
// analytics skill uses.
func runI18N(args []string) {
	input := "examples/crm"
	locale := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-o", "--output":
			// Kept out on purpose: scaffold writes into the INPUT tree, which
			// is the whole point. An output flag would let it write the
			// corpus into the product tree, where publish would clear it.
			fatal("i18n scaffold writes into the input directory; -o is not accepted")
		case "--locale":
			if i+1 >= len(args) {
				fatal("--locale requires a locale tag")
			}
			locale = args[i+1]
			i++
		default:
			if strings.HasPrefix(args[i], "-") {
				fatal("unknown flag: %s", args[i])
			}
			input = args[i]
		}
	}

	// The key set needs the lowered pages (view-scope keys are derived from
	// them), so scaffold runs the real pipeline into a throwaway directory.
	// Nothing is rendered and nothing survives: the compile path is reused,
	// not re-implemented.
	tmp, err := os.MkdirTemp("", "scc-i18n-scaffold-")
	if err != nil {
		fatal("create temporary output: %v", err)
	}
	defer os.RemoveAll(tmp)

	res, err := compile.Run(compile.Options{InputDir: input, OutputDir: tmp})
	if err != nil {
		fatal("scaffold requires a valid compile: %v", err)
	}
	if res.FrontendV2 == nil || res.FrontendV2.I18N == nil {
		fatal("%s declares no locales; add a top-level `locales:` list (BIR 0.6, RFC-0007 §11.3)", input)
	}
	carrier := res.FrontendV2.I18N
	locales := carrier.Locales[1:]
	if locale != "" {
		found := false
		for _, l := range locales {
			if l == locale {
				found = true
				break
			}
		}
		if !found {
			fatal("--locale %q is not a declared target locale (declared: %s; the first entry is the source language and has no corpus)",
				locale, strings.Join(carrier.Locales, ", "))
		}
		locales = []string{locale}
	}

	for _, l := range locales {
		seeded, err := writeI18NScaffoldOnce(input, l, carrier.Keys)
		if err != nil {
			fatal("seed %s: %v", i18n.CorpusRelPath(l), err)
		}
		path := filepath.Join(input, filepath.FromSlash(i18n.CorpusRelPath(l)))
		if seeded {
			fmt.Printf("  wrote: %s (once)\n", path)
		} else {
			fmt.Printf("  kept:  %s (once; an existing file is never overwritten)\n", path)
		}
	}
}

// writeI18NScaffoldOnce seeds <input>/i18n/<locale>.yaml and reports whether
// it created the file. Factored out so cmd/scc's test can pin the once axis
// directly, exactly as writeAnalyticsSkillOnce is pinned.
func writeI18NScaffoldOnce(inputDir, locale string, keys []tir.I18NKey) (bool, error) {
	w := render2.NewWriter(inputDir)
	return w.WriteOnce(i18n.CorpusRelPath(locale), i18n.ScaffoldBytes(locale, keys))
}
