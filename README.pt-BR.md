<p align="center"><img src="assets/demo.gif" alt="ARA 1000 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1000 logo" width="120"></p>

# ARA 1000 — Monitor de Rios

**Nível, vazão, turbidez e chuva por trecho — com faixas de alerta, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1000/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1000 acompanha indicadores de rios a partir de leituras que você fornece: classifica cada trecho em normal / atenção / alerta / enchente, calcula tendência, classe de turbidez, vazão média e chuva total, e ordena os alertas por gravidade.

- Régua vertical de nível com faixas de alerta e cartões de indicadores
- Lista de alertas por trecho ordenada por gravidade
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1000](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1000 demo
./bin/ara1000 analyze exemplo/leituras.json
./bin/ara1000 grafico assets/grafico.svg
./bin/ara1000 serve   # http://127.0.0.1:10000
make check
```

## Demo determinística

```text
ARA 1000 — River Monitor (demo, 2026-12-17)
- Foz Serena        5.18 m  flood     trend +0.32 m  flow  240.8 m3/s  rain  52.3 mm  very_muddy
- Bridge km 42      4.62 m  alert     trend +0.52 m  flow  186.0 m3/s  rain  38.5 mm  muddy
max 5.18 m at Foz Serena · mean flow 117.68 m3/s · rain total 117.8 mm · 3 alerts
```

## Entrada de exemplo

See [`exemplo/`](exemplo/) — fictional, fixed data (reference date 2026-12-17), fully offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1000","porta":10000}` |
| GET | `/api/demo` | deterministic demo summary |
| POST | `/api/analyze` | analyze `{"readings":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

É um organizador local das leituras que você fornece. **Não** substitui órgãos oficiais de monitoramento nem a defesa civil, e suas faixas são limiares ilustrativos, não previsão oficial de enchente. Em emergência, siga as orientações oficiais.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
