<p align="center"><img src="assets/demo.gif" alt="ARA 1000 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1000 logo" width="120"></p>

# ARA 1000 — Monitor de Ríos

**Nivel, caudal, turbidez y lluvia por tramo — con bandas de alerta, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1000/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1000 sigue indicadores de ríos a partir de lecturas que aportas: clasifica cada tramo en normal / atención / alerta / inundación, calcula tendencia, clase de turbidez, caudal medio y lluvia total, y ordena las alertas por gravedad.

- Regla vertical de nivel con bandas de alerta y tarjetas de indicadores
- Lista de alertas por tramo ordenada por gravedad
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1000](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1000 demo
./bin/ara1000 analyze exemplo/leituras.json
./bin/ara1000 grafico assets/grafico.svg
./bin/ara1000 serve   # http://127.0.0.1:10000
make check
```

## Demo determinista

```text
ARA 1000 — River Monitor (demo, 2026-12-17)
- Foz Serena        5.18 m  flood     trend +0.32 m  flow  240.8 m3/s  rain  52.3 mm  very_muddy
- Bridge km 42      4.62 m  alert     trend +0.52 m  flow  186.0 m3/s  rain  38.5 mm  muddy
max 5.18 m at Foz Serena · mean flow 117.68 m3/s · rain total 117.8 mm · 3 alerts
```

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — fictional, fixed data (reference date 2026-12-17), fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1000","porta":10000}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | analyze `{"readings":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Es un organizador local de las lecturas que aportas. **No** sustituye a los organismos oficiales de monitoreo ni a defensa civil, y sus bandas son umbrales ilustrativos, no pronóstico oficial de inundaciones. En una emergencia, sigue las indicaciones oficiales.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
