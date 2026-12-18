# ARA 1636 · Laboratório de Vulcões e Terremotos

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Veja a agulha escrever o pulso do planeta.

## O que faz

Um laboratório de ondas sísmicas e tipos de vulcão: a partir de magnitude, profundidade, distância e sílica do magma, estima tempos de viagem das ondas P e S, o intervalo S–P usado para localizar epicentros, um índice de tremor e um índice de explosividade guiado pela sílica.

Interface: seismograph trace · acento `#22d3ee` · Go · trilíngue EN/PT/ES (inglês padrão, seletor + preferência salva).

## Demo (determinística, offline)

Entrada: `magnitude=6.2`, `depth_km=35`, `distance_km=120`, `silica_pct=62`

| | |
|---|---|
| Índice de tremor | 112.75 |
| Tempo da onda P (s) | 20 |
| Tempo da onda S (s) | 34.2857 |
| Intervalo S–P (s) | 14.2857 |
| Índice de explosividade | 74.4 |

## Print

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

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

## Testes

`make check` roda a suíte completa (incluindo checagens trilíngues), regenera o gráfico e faz diff, e roda a demo e o comando principal no exemplo.

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:16360`, sem rede externa, sem CDN, sem telemetria, zero dependências (só biblioteca padrão).

## Limites honestos

Ferramenta educacional com as simplificações declaradas na interface. Não substitui professor, manual de laboratório nem julgamento profissional. Modelo de ensino com velocidades de onda fixas; não é um sistema de alerta. Para eventos reais, siga os serviços oficiais de sismologia e defesa civil.

## Licença

MIT © 2026 allyxzs
