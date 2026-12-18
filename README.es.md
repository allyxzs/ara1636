# ARA 1636 · Laboratorio de Volcanes y Terremotos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Mira la aguja escribir el pulso del planeta.

## Qué hace

Un laboratorio de ondas sísmicas y tipos de volcán: desde magnitud, profundidad, distancia y sílice del magma, estima tiempos de viaje de las ondas P y S, el intervalo S–P usado para localizar epicentros, un índice de sacudida y un índice de explosividad guiado por la sílice.

Interfaz: seismograph trace · acento `#22d3ee` · Go · trilingüe EN/PT/ES (inglés por defecto, selector + preferencia guardada).

## Demo (determinista, sin conexión)

Entrada: `magnitude=6.2`, `depth_km=35`, `distance_km=120`, `silica_pct=62`

| | |
|---|---|
| Índice de sacudida | 112.75 |
| Tiempo de onda P (s) | 20 |
| Tiempo de onda S (s) | 34.2857 |
| Intervalo S–P (s) | 14.2857 |
| Índice de explosividad | 74.4 |

## Captura

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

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

## Pruebas

`make check` ejecuta la suite completa (incluidas comprobaciones trilingües), regenera el gráfico y lo compara, y ejecuta la demo y el comando principal en el ejemplo.

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1:16360`, sin red externa, sin CDN, sin telemetría, cero dependencias (solo biblioteca estándar).

## Límites honestos

Herramienta educativa con las simplificaciones declaradas en la interfaz. No sustituye a un profesor, manual de laboratorio ni juicio profesional. Modelo de enseñanza con velocidades de onda fijas; no es un sistema de alerta. Para eventos reales, sigue los servicios oficiales de sismología y defensa civil.

## Licencia

MIT © 2026 allyxzs
