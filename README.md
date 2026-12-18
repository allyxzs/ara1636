# ARA 1636 · Volcano and Earthquake Lab

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Watch the needle write the planet's pulse.

## What it does

A laboratory for seismic waves and volcano types: from magnitude, depth, distance and magma silica it estimates P- and S-wave travel times, the S–P gap used to locate epicentres, a shaking index and a silica-driven explosivity index.

Interface: seismograph trace · accent `#22d3ee` · Go · trilingual EN/PT/ES (English default, selector + saved preference).

## Demo (deterministic, offline)

Input: `magnitude=6.2`, `depth_km=35`, `distance_km=120`, `silica_pct=62`

| | |
|---|---|
| Shaking index | 112.75 |
| P-wave time (s) | 20 |
| S-wave time (s) | 34.2857 |
| S–P gap (s) | 14.2857 |
| Explosivity index | 74.4 |

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## Run

```sh
./bin/ara1636 demo
./bin/ara1636 analyze exemplo/entrada.json
./bin/ara1636 grafico assets/grafico.svg
./bin/ara1636 serve   # http://127.0.0.1:16360
./bin/ara1636 --version
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1636","porta":16360}`
- `GET /api/demo`
- `POST /api/analyze` with a JSON body like `exemplo/entrada.json`

## Tests

`make check` runs the full test suite (including trilingual checks), regenerates the chart and diffs it, and runs the demo and the main command on the example.

## Privacy

Local and private: the server binds only to `127.0.0.1:16360`, no external network, no CDN, no telemetry, zero dependencies (standard library only).

## Honest limits

Educational tool with the simplifications stated in the interface. It does not replace a teacher, laboratory manual or professional judgement. Teaching model with fixed wave speeds; it is not an alert system. For real events follow official seismological and civil-defence services.

## License

MIT © 2026 allyxzs
