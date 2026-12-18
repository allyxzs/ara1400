package main

import (
	"fmt"
	"math"
	"sort"
)

// Simplified two-body orbital mechanics around Earth. All estimates are
// educational approximations from altitude/inclination/eccentricity only;
// they do not replace official ephemerides or TLE data.
const (
	earthRadiusKm = 6371.0
	muEarth       = 398600.4418 // km^3/s^2, standard gravitational parameter
)

type Satellite struct {
	Name           string  `json:"name"`
	AltitudeKm     float64 `json:"altitude_km"` // mean altitude: semi-major axis minus Earth radius
	InclinationDeg float64 `json:"inclination_deg"`
	Eccentricity   float64 `json:"eccentricity"`
	Purpose        string  `json:"purpose,omitempty"`
}

type OrbitReport struct {
	Name            string  `json:"name"`
	Purpose         string  `json:"purpose,omitempty"`
	AltitudeKm      float64 `json:"altitude_km"`
	InclinationDeg  float64 `json:"inclination_deg"`
	Eccentricity    float64 `json:"eccentricity"`
	Regime          string  `json:"regime"` // LEO|MEO|GEO|HEO
	SemiMajorKm     float64 `json:"semi_major_km"`
	PeriodMin       float64 `json:"period_min"`
	PeriodHuman     string  `json:"period_human"`
	VelocityKmS     float64 `json:"velocity_km_s"`
	OrbitsPerDay    float64 `json:"orbits_per_day"`
	FootprintKm     float64 `json:"footprint_km"`      // horizon footprint diameter
	HorizonAngleDeg float64 `json:"horizon_angle_deg"` // Earth-central angle to horizon
	EclipseFraction float64 `json:"eclipse_fraction"`  // approx. worst-case (beta=0) share in shadow
	EclipseMin      float64 `json:"eclipse_min"`
	PerigeeKm       float64 `json:"perigee_km"`
	ApogeeKm        float64 `json:"apogee_km"`
	ExplanationEN   string  `json:"explanation_en"`
	ExplanationPT   string  `json:"explanation_pt"`
	ExplanationES   string  `json:"explanation_es"`
}

type RegimeCounts struct {
	LEO int `json:"LEO"`
	MEO int `json:"MEO"`
	GEO int `json:"GEO"`
	HEO int `json:"HEO"`
}

type Summary struct {
	Agent          string        `json:"agent"`
	Date           string        `json:"date"`
	Count          int           `json:"count"`
	Regimes        RegimeCounts  `json:"regimes"`
	Fastest        string        `json:"fastest"`
	MaxVelocityKmS float64       `json:"max_velocity_km_s"`
	LongestPeriod  string        `json:"longest_period"`
	MaxPeriodMin   float64       `json:"max_period_min"`
	Reports        []OrbitReport `json:"reports"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// RegimeOf classifies an orbit: highly eccentric orbits are HEO regardless of
// mean altitude; otherwise LEO <= 2000 km, MEO below the GEO belt, GEO in the
// geostationary belt, HEO beyond it.
func RegimeOf(altitudeKm, eccentricity float64) string {
	switch {
	case eccentricity >= 0.4:
		return "HEO"
	case altitudeKm <= 2000:
		return "LEO"
	case altitudeKm < 34000:
		return "MEO"
	case altitudeKm <= 37500:
		return "GEO"
	default:
		return "HEO"
	}
}

// PeriodMinutes applies Kepler's third law for a two-body orbit.
func PeriodMinutes(semiMajorKm float64) float64 {
	return 2 * math.Pi * math.Sqrt(math.Pow(semiMajorKm, 3)/muEarth) / 60
}

// CircularVelocityKmS is the circular-orbit speed at the semi-major axis.
func CircularVelocityKmS(semiMajorKm float64) float64 {
	return math.Sqrt(muEarth / semiMajorKm)
}

func periodHuman(min float64) string {
	if min < 180 {
		return fmt.Sprintf("%.1f min", min)
	}
	h := int(min) / 60
	m := int(math.Round(min)) % 60
	return fmt.Sprintf("%dh %02dmin", h, m)
}

func explanations(r OrbitReport) (string, string, string) {
	regimeText := map[string][3]string{
		"LEO": {"low Earth orbit: short period, fast ground passes, small footprint per satellite",
			"órbita terrestre baixa: período curto, passagens rápidas sobre o solo, pegada pequena por satélite",
			"órbita terrestre baja: periodo corto, pasadas rápidas sobre el suelo, huella pequeña por satélite"},
		"MEO": {"medium Earth orbit: a few orbits per day and a wide footprint, typical of navigation constellations",
			"órbita terrestre média: poucas órbitas por dia e pegada ampla, típica de constelações de navegação",
			"órbita terrestre media: pocas órbitas por día y huella amplia, típica de constelaciones de navegación"},
		"GEO": {"geostationary belt: period matches Earth's rotation, so it stays over nearly the same longitude",
			"cinturão geoestacionário: o período acompanha a rotação da Terra, ficando quase sobre a mesma longitude",
			"cinturón geoestacionario: el periodo acompaña la rotación de la Tierra, quedando casi sobre la misma longitud"},
		"HEO": {"highly elliptical / high orbit: long dwell near apogee, fast swing through perigee",
			"órbita alta / muito elíptica: permanência longa perto do apogeu e passagem rápida pelo perigeu",
			"órbita alta / muy elíptica: permanencia larga cerca del apogeo y paso rápido por el perigeo"},
	}[r.Regime]
	en := fmt.Sprintf("%s — %s. One orbit takes %s at about %.2f km/s (%.2f orbits/day); the horizon footprint spans roughly %.0f km and up to ~%.0f%% of each orbit may be in Earth's shadow (simplified estimate).",
		r.Regime, regimeText[0], r.PeriodHuman, r.VelocityKmS, r.OrbitsPerDay, r.FootprintKm, r.EclipseFraction*100)
	pt := fmt.Sprintf("%s — %s. Uma órbita leva %s a cerca de %.2f km/s (%.2f órbitas/dia); a pegada no horizonte cobre aproximadamente %.0f km e até ~%.0f%% de cada órbita pode ficar na sombra da Terra (estimativa simplificada).",
		r.Regime, regimeText[1], r.PeriodHuman, r.VelocityKmS, r.OrbitsPerDay, r.FootprintKm, r.EclipseFraction*100)
	es := fmt.Sprintf("%s — %s. Una órbita tarda %s a unos %.2f km/s (%.2f órbitas/día); la huella en el horizonte cubre aproximadamente %.0f km y hasta ~%.0f%% de cada órbita puede estar en la sombra de la Tierra (estimación simplificada).",
		r.Regime, regimeText[2], r.PeriodHuman, r.VelocityKmS, r.OrbitsPerDay, r.FootprintKm, r.EclipseFraction*100)
	return en, pt, es
}

func Analyze(sats []Satellite) (Summary, error) {
	if len(sats) == 0 {
		return Summary{}, fmt.Errorf("no satellites")
	}
	s := Summary{Agent: "ara1400", Date: "2026-12-18", Count: len(sats)}
	for _, sat := range sats {
		if sat.Name == "" {
			return Summary{}, fmt.Errorf("satellite without name")
		}
		if sat.AltitudeKm < 80 || sat.AltitudeKm > 300000 {
			return Summary{}, fmt.Errorf("altitude out of range (80..300000 km) in %s", sat.Name)
		}
		if sat.InclinationDeg < 0 || sat.InclinationDeg > 180 {
			return Summary{}, fmt.Errorf("inclination out of range (0..180 deg) in %s", sat.Name)
		}
		if sat.Eccentricity < 0 || sat.Eccentricity > 0.9 {
			return Summary{}, fmt.Errorf("eccentricity out of range (0..0.9) in %s", sat.Name)
		}
		a := earthRadiusKm + sat.AltitudeKm
		period := PeriodMinutes(a)
		horizon := math.Acos(earthRadiusKm / a) // radians, Earth-central angle
		eclipse := math.Asin(earthRadiusKm/a) / math.Pi
		r := OrbitReport{
			Name: sat.Name, Purpose: sat.Purpose, AltitudeKm: sat.AltitudeKm,
			InclinationDeg: sat.InclinationDeg, Eccentricity: sat.Eccentricity,
			Regime: RegimeOf(sat.AltitudeKm, sat.Eccentricity), SemiMajorKm: round2(a),
			PeriodMin: round2(period), PeriodHuman: periodHuman(period),
			VelocityKmS: round3(CircularVelocityKmS(a)), OrbitsPerDay: round2(1440 / period),
			FootprintKm: round2(2 * earthRadiusKm * horizon), HorizonAngleDeg: round2(horizon * 180 / math.Pi),
			EclipseFraction: round3(eclipse), EclipseMin: round2(eclipse * period),
			PerigeeKm: round2(a*(1-sat.Eccentricity) - earthRadiusKm),
			ApogeeKm:  round2(a*(1+sat.Eccentricity) - earthRadiusKm),
		}
		r.ExplanationEN, r.ExplanationPT, r.ExplanationES = explanations(r)
		s.Reports = append(s.Reports, r)
		switch r.Regime {
		case "LEO":
			s.Regimes.LEO++
		case "MEO":
			s.Regimes.MEO++
		case "GEO":
			s.Regimes.GEO++
		case "HEO":
			s.Regimes.HEO++
		}
		if r.VelocityKmS > s.MaxVelocityKmS {
			s.MaxVelocityKmS, s.Fastest = r.VelocityKmS, r.Name
		}
		if r.PeriodMin > s.MaxPeriodMin {
			s.MaxPeriodMin, s.LongestPeriod = r.PeriodMin, r.Name
		}
	}
	sort.SliceStable(s.Reports, func(i, j int) bool { return s.Reports[i].PeriodMin < s.Reports[j].PeriodMin })
	return s, nil
}

// DemoSatellites is a fixed, offline catalog of well-known orbit types
// (approximate published altitudes/inclinations, reference date 2026-12-18).
func DemoSatellites() []Satellite {
	return []Satellite{
		{"ISS", 408, 51.6, 0.0005, "crewed station"},
		{"Hubble", 535, 28.5, 0.0003, "space telescope"},
		{"Broadband LEO", 550, 53.0, 0.0001, "internet constellation shell"},
		{"Polar weather", 850, 98.7, 0.001, "sun-synchronous weather"},
		{"GPS", 20200, 55.0, 0.01, "navigation (MEO)"},
		{"Molniya", 20189, 63.4, 0.72, "highly elliptical comms"},
		{"Weather GEO", 35786, 0.1, 0.0002, "geostationary weather"},
	}
}
