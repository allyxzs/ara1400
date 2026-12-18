<p align="center"><img src="assets/demo.gif" alt="ARA 1400 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1400 logo" width="120"></p>

# ARA 1400 — Observatório · Órbitas

**Registra e explica órbitas e passagens de satélites — período, velocidade, regime e pegada, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1400/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1400 é um console de anéis orbitais com catálogo embutido de tipos de órbita conhecidos (ISS, Hubble, banda larga LEO, meteorologia polar, GPS, Molniya, meteorologia GEO) e uma calculadora de Kepler para os seus satélites. A partir de altitude média, inclinação e excentricidade, calcula:

- Período orbital (terceira lei de Kepler) e velocidade de órbita circular
- Classificação de regime: LEO / MEO / GEO / HEO
- Órbitas por dia (passagens), diâmetro da pegada no horizonte e ângulo central até o horizonte
- Fração aproximada de eclipse (pior caso do ângulo beta) e altitudes de perigeu/apogeu
- Explicação em linguagem simples de cada órbita em inglês, português e espanhol

- Anéis orbitais em destaque (espaçamento log de altitude) com catálogo clicável de satélites
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1400](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1400 demo
./bin/ara1400 demo --lang pt
./bin/ara1400 orbita exemplo/orbitas.json
./bin/ara1400 grafico assets/grafico.svg
./bin/ara1400 serve   # http://127.0.0.1:14000
make check
```

## Demo determinística

```text
ARA 1400 — Observatório · Órbitas (demo, 2026-12-18)
- ISS              LEO alt      408 km  inc  51.6°  period 92.6 min  vel  7.668 km/s  15.55 orbits/day  footprint    4443 km  eclipse ~39%
- Hubble           LEO alt      535 km  inc  28.5°  period 95.2 min  vel  7.597 km/s  15.13 orbits/day  footprint    5048 km  eclipse ~37%
- Broadband LEO    LEO alt      550 km  inc  53.0°  period 95.5 min  vel  7.589 km/s  15.08 orbits/day  footprint    5114 km  eclipse ~37%
- Polar weather    LEO alt      850 km  inc  98.7°  period 101.8 min vel  7.430 km/s  14.15 orbits/day  footprint    6245 km  eclipse ~34%
- Molniya          HEO alt    20189 km  inc  63.4°  period 11h 58min vel  3.874 km/s   2.01 orbits/day  footprint   16929 km  eclipse ~8%
- GPS              MEO alt    20200 km  inc  55.0°  period 11h 58min vel  3.873 km/s   2.00 orbits/day  footprint   16930 km  eclipse ~8%
- Weather GEO      GEO alt    35786 km  inc   0.1°  period 23h 56min vel  3.075 km/s   1.00 orbits/day  footprint   18082 km  eclipse ~5%
7 satélites · LEO 4 MEO 1 GEO 1 HEO 1 · mais rápido ISS (7.668 km/s) · maior período Weather GEO (23h 56min)
```

## Exemplo de entrada

Veja [`exemplo/orbitas.json`](exemplo/orbitas.json) — dados fixos de catálogo (data de referência 2026-12-18), totalmente offline. Cada satélite: `name`, `altitude_km` (altitude média), `inclination_deg`, `eccentricity`, `purpose` opcional.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1400","porta":14000}` |
| GET | `/api/demo` | resumo determinístico do catálogo demo |
| POST | `/api/orbita` | calcula `{"satellites":[...]}` (alias `/api/orbit`) |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem o núcleo orbital (classificação de regime, períodos de Kepler de ISS/GPS/GEO, faixas de eclipse/pegada, perigeu/apogeu do Molniya, erros de validação), a API HTTP e a página/READMEs trilíngues (mesmo conjunto de chaves i18n em EN/PT/ES, seletor de idioma, READMEs interligados).

## Privacidade

Roda só em `127.0.0.1:14000`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

São **estimativas orbitais simplificadas de Kepler de dois corpos**, só a partir de altitude, inclinação e excentricidade. **Não** substituem efemérides nem TLE oficiais: passagens e posições reais dependem de época, arrasto atmosférico, achatamento da Terra, manobras e dos elementos orbitais reais do satélite. Altitudes/inclinações do catálogo são valores publicados aproximados, e a fração de eclipse assume o pior caso do ângulo beta.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
