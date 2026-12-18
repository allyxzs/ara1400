package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestRegimeOf(t *testing.T) {
	cases := []struct {
		alt, ecc float64
		want     string
	}{{408, 0, "LEO"}, {2000, 0, "LEO"}, {20200, 0.01, "MEO"}, {35786, 0, "GEO"}, {20189, 0.72, "HEO"}, {50000, 0, "HEO"}}
	for _, c := range cases {
		if got := RegimeOf(c.alt, c.ecc); got != c.want {
			t.Errorf("RegimeOf(%v,%v)=%s want %s", c.alt, c.ecc, got, c.want)
		}
	}
}

func TestKeplerKnownOrbits(t *testing.T) {
	// ISS ~92.7 min, GEO ~1436 min (sidereal day), GPS ~718 min.
	if p := PeriodMinutes(earthRadiusKm + 408); math.Abs(p-92.7) > 1.5 {
		t.Errorf("ISS period %.2f", p)
	}
	if p := PeriodMinutes(earthRadiusKm + 35786); math.Abs(p-1436) > 3 {
		t.Errorf("GEO period %.2f", p)
	}
	if p := PeriodMinutes(earthRadiusKm + 20200); math.Abs(p-718) > 4 {
		t.Errorf("GPS period %.2f", p)
	}
	if v := CircularVelocityKmS(earthRadiusKm + 408); math.Abs(v-7.67) > 0.05 {
		t.Errorf("ISS velocity %.3f", v)
	}
}

func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoSatellites())
	if err != nil || s.Count != 7 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Regimes.LEO != 4 || s.Regimes.MEO != 1 || s.Regimes.GEO != 1 || s.Regimes.HEO != 1 {
		t.Fatalf("regimes %+v", s.Regimes)
	}
	if s.Fastest != "ISS" || s.LongestPeriod != "Weather GEO" {
		t.Fatalf("fastest=%s longest=%s", s.Fastest, s.LongestPeriod)
	}
	iss := s.Reports[0]
	if iss.Name != "ISS" || iss.OrbitsPerDay < 15 || iss.OrbitsPerDay > 16 {
		t.Fatalf("iss %+v", iss)
	}
	if iss.EclipseFraction < 0.3 || iss.EclipseFraction > 0.45 {
		t.Fatalf("iss eclipse %v", iss.EclipseFraction)
	}
	if iss.FootprintKm < 4000 || iss.FootprintKm > 5200 {
		t.Fatalf("iss footprint %v", iss.FootprintKm)
	}
	for _, r := range s.Reports {
		if r.ExplanationEN == "" || r.ExplanationPT == "" || r.ExplanationES == "" {
			t.Fatalf("missing explanation %s", r.Name)
		}
	}
	var molniya OrbitReport
	for _, r := range s.Reports {
		if r.Name == "Molniya" {
			molniya = r
		}
	}
	if molniya.PerigeeKm > 1500 || molniya.ApogeeKm < 35000 {
		t.Fatalf("molniya perigee/apogee %.0f/%.0f", molniya.PerigeeKm, molniya.ApogeeKm)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	bad := [][]Satellite{
		nil,
		{{"", 500, 50, 0, ""}},
		{{"x", 10, 50, 0, ""}},
		{{"x", 500, 200, 0, ""}},
		{{"x", 500, 50, 0.95, ""}},
	}
	for i, b := range bad {
		if _, err := Analyze(b); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoSatellites()), ChartSVG(DemoSatellites())
	if a != b || !strings.Contains(a, "Weather GEO") || !strings.Contains(a, "#7dd3fc") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1400-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "#7dd3fc"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"original", "title", "subtitle", "console", "ringhint", "velocity", "orbitsday", "footprint", "eclipse", "altitude", "inclination", "catalog", "try", "tryhint", "analyze", "limits", "ok", "err", "perorbit"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
