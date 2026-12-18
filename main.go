
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func show(s Summary, lang string) {
	title := "ARA 2084 — Geoengineering Scenarios Lab (demo, 2026-12-18)"
	if lang == "pt" {
		title = "ARA 2084 — Laboratório de Cenários de Geoengenharia (demo, 2026-12-18)"
	} else if lang == "es" {
		title = "ARA 2084 — Laboratorio de Escenarios de Geoingeniería (demo, 2026-12-18)"
	}
	fmt.Println(title)
	for _, it := range s.Items {
		fmt.Printf("- %-38s %5.1f %-9s %s -> %v\n", it.Name, it.Score, it.Grade, it.Detail, it.Flags)
	}
	fmt.Printf("%d scenarios · mean risk %.1f · %d severe · max cooling %.2f K\n",
		s.Count, s.MeanScore, s.Severe, s.MaxCoolingK)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2084 1.0.0")
	case "demo":
		s, _ := Assess(DemoScenarios())
		show(s, lang)
	case "scenario":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara2084 scenario exemplo/scenarios.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Assess(in.Scenarios)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		fmt.Println("ARA 2084 Geoengineering Scenarios Lab at http://127.0.0.1:20840")
		if err := http.ListenAndServe("127.0.0.1:20840", handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | scenario <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
