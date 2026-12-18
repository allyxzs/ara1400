package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1400 — Observatory · Orbits (demo, 2026-12-18)",
		"pt": "ARA 1400 — Observatório · Órbitas (demo, 2026-12-18)",
		"es": "ARA 1400 — Observatorio · Órbitas (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-16s %-3s alt %8.0f km  inc %5.1f°  period %-9s vel %6.3f km/s  %5.2f orbits/day  footprint %7.0f km  eclipse ~%.0f%%\n",
			r.Name, r.Regime, r.AltitudeKm, r.InclinationDeg, r.PeriodHuman, r.VelocityKmS, r.OrbitsPerDay, r.FootprintKm, r.EclipseFraction*100)
	}
	foot := map[string]string{
		"en": "%d satellites · LEO %d MEO %d GEO %d HEO %d · fastest %s (%.3f km/s) · longest period %s (%s)\n",
		"pt": "%d satélites · LEO %d MEO %d GEO %d HEO %d · mais rápido %s (%.3f km/s) · maior período %s (%s)\n",
		"es": "%d satélites · LEO %d MEO %d GEO %d HEO %d · más rápido %s (%.3f km/s) · periodo más largo %s (%s)\n",
	}
	longest := ""
	for _, r := range s.Reports {
		if r.Name == s.LongestPeriod {
			longest = r.PeriodHuman
		}
	}
	fmt.Printf(foot[lang], s.Count, s.Regimes.LEO, s.Regimes.MEO, s.Regimes.GEO, s.Regimes.HEO,
		s.Fastest, s.MaxVelocityKmS, s.LongestPeriod, longest)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1400 1.0.0")
	case "demo":
		s, err := Analyze(DemoSatellites())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "orbita", "orbit", "órbita":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1400 orbita exemplo/orbitas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req orbitRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Satellites)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoSatellites())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | orbita <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
