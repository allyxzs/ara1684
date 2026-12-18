# ARA 1684 · Relativity Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Special relativity notebook: Lorentz factor, time dilation and length contraction for a traveler moving at a fraction of light speed.

## What it does

γ = 1/√(1−β²); dilated time = γ·τ; contracted length = L/γ.

- Speed (fraction of c): `0.8`
- Proper time (years): `10`
- Distance at rest (light-years): `20`

Demo inputs `[0.8, 10, 20]` → **Lorentz factor γ = 1.66667 γ**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```sh
make serve   # http://127.0.0.1:16840
./bin/ara1684 demo
./bin/ara1684 calc exemplo/entrada.json
./bin/ara1684 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1684","porta":16840}` · `GET /api/demo` · `POST /api/calc` with `{"x":…,"y":…,"z":…}`.

## Tests

```sh
make check   # tests + demo + grafico diff + example
```
Tests cover the core formula, the trilingual page (EN/PT/ES dictionaries with identical keys, selector, saved preference) and the three READMEs.

## Privacy

Local-first and private: binds only to `127.0.0.1:16840`, standard library only, zero dependencies, no CDN, no telemetry, no account. The demo is deterministic and offline (fixed reference date 2026-12-18, fictional inputs).

## Honest limits

Local and private: your data never leaves this machine. Simplified educational model — inputs are not validated against real instruments and results carry the uncertainty of the stated factors.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
