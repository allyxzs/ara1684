# ARA 1684 · Cuaderno de Relatividad

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Cuaderno de relatividad especial: factor de Lorentz, dilatación del tiempo y contracción de longitud para un viajero a una fracción de la velocidad de la luz.

## Qué hace

γ = 1/√(1−β²); tiempo dilatado = γ·τ; longitud contraída = L/γ.

- Velocidad (fraction of c): `0.8`
- Tiempo propio (years): `10`
- Distancia en reposo (light-years): `20`

Entradas de la demo `[0.8, 10, 20]` → **Factor de Lorentz γ = 1.66667 γ**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```sh
make serve   # http://127.0.0.1:16840
./bin/ara1684 demo
./bin/ara1684 calc exemplo/entrada.json
./bin/ara1684 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1684","porta":16840}` · `GET /api/demo` · `POST /api/calc` con `{"x":…,"y":…,"z":…}`.

## Pruebas

```sh
make check   # pruebas + demo + diff del gráfico + ejemplo
```
Las pruebas cubren la fórmula central, la página trilingüe (diccionarios EN/PT/ES con claves idénticas, selector, preferencia guardada) y los tres README.

## Privacidad

Local y privado: escucha solo en `127.0.0.1:16840`, solo biblioteca estándar, cero dependencias, sin CDN, sin telemetría, sin cuenta. La demo es determinista y offline (fecha de referencia fija 2026-12-18, entradas ficticias).

## Límites honestos

Local y privado: tus datos nunca salen de esta máquina. Modelo educativo simplificado — las entradas no se validan contra instrumentos reales y los resultados llevan la incertidumbre de los factores declarados.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
