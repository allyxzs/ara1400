<p align="center"><img src="assets/demo.gif" alt="ARA 1400 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1400 logo" width="120"></p>

# ARA 1400 — Observatorio · Órbitas

**Registra y explica órbitas y pasadas de satélites — periodo, velocidad, régimen y huella, solo en tu máquina.**

Nombre original (ejemplo fijo): **Observatório · Órbitas**.

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1400/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1400 es una consola de anillos orbitales con un catálogo integrado de tipos de órbita conocidos (ISS, Hubble, banda ancha LEO, meteorología polar, GPS, Molniya, meteorología GEO) y una calculadora de Kepler para tus satélites. Desde la altitud media, la inclinación y la excentricidad calcula:

- Periodo orbital (tercera ley de Kepler) y velocidad de órbita circular
- Clasificación de régimen: LEO / MEO / GEO / HEO
- Órbitas por día (pasadas), diámetro de la huella en el horizonte y ángulo central hasta el horizonte
- Fracción aproximada de eclipse (peor caso del ángulo beta) y altitudes de perigeo/apogeo
- Explicación en lenguaje sencillo de cada órbita en inglés, portugués y español

- Anillos orbitales protagonistas (espaciado log de altitud) con catálogo de satélites clicable
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1400](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1400 demo
./bin/ara1400 demo --lang es
./bin/ara1400 orbita exemplo/orbitas.json
./bin/ara1400 grafico assets/grafico.svg
./bin/ara1400 serve   # http://127.0.0.1:14000
make check
```

## Demo determinista

```text
ARA 1400 — Observatorio · Órbitas (demo, 2026-12-18)
- ISS              LEO alt      408 km  inc  51.6°  period 92.6 min  vel  7.668 km/s  15.55 orbits/day  footprint    4443 km  eclipse ~39%
- Hubble           LEO alt      535 km  inc  28.5°  period 95.2 min  vel  7.597 km/s  15.13 orbits/day  footprint    5048 km  eclipse ~37%
- Broadband LEO    LEO alt      550 km  inc  53.0°  period 95.5 min  vel  7.589 km/s  15.08 orbits/day  footprint    5114 km  eclipse ~37%
- Polar weather    LEO alt      850 km  inc  98.7°  period 101.8 min vel  7.430 km/s  14.15 orbits/day  footprint    6245 km  eclipse ~34%
- Molniya          HEO alt    20189 km  inc  63.4°  period 11h 58min vel  3.874 km/s   2.01 orbits/day  footprint   16929 km  eclipse ~8%
- GPS              MEO alt    20200 km  inc  55.0°  period 11h 58min vel  3.873 km/s   2.00 orbits/day  footprint   16930 km  eclipse ~8%
- Weather GEO      GEO alt    35786 km  inc   0.1°  period 23h 56min vel  3.075 km/s   1.00 orbits/day  footprint   18082 km  eclipse ~5%
7 satélites · LEO 4 MEO 1 GEO 1 HEO 1 · más rápido ISS (7.668 km/s) · periodo más largo Weather GEO (23h 56min)
```

## Ejemplo de entrada

Mira [`exemplo/orbitas.json`](exemplo/orbitas.json) — datos fijos de catálogo (fecha de referencia 2026-12-18), totalmente sin conexión. Cada satélite: `name`, `altitude_km` (altitud media), `inclination_deg`, `eccentricity`, `purpose` opcional.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1400","porta":14000}` |
| GET | `/api/demo` | resumen determinista del catálogo demo |
| POST | `/api/orbita` | calcula `{"satellites":[...]}` (alias `/api/orbit`) |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren el núcleo orbital (clasificación de régimen, periodos de Kepler de ISS/GPS/GEO, rangos de eclipse/huella, perigeo/apogeo del Molniya, errores de validación), la API HTTP y la página/READMEs trilingües (mismo conjunto de claves i18n en EN/PT/ES, selector de idioma, READMEs enlazados).

## Privacidad

Funciona solo en `127.0.0.1:14000`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Son **estimaciones orbitales simplificadas de Kepler de dos cuerpos**, solo desde altitud, inclinación y excentricidad. **No** sustituyen efemérides ni TLE oficiales: las pasadas y posiciones reales dependen de la época, el arrastre atmosférico, el achatamiento de la Tierra, las maniobras y los elementos orbitales reales del satélite. Las altitudes/inclinaciones del catálogo son valores publicados aproximados, y la fracción de eclipse asume el peor caso del ángulo beta.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
