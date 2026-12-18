# ARA 1684 · Caderno de Relatividade

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="150" alt="logo">

> Caderno de relatividade restrita: fator de Lorentz, dilatação do tempo e contração do comprimento para um viajante a uma fração da velocidade da luz.

## O que faz

γ = 1/√(1−β²); tempo dilatado = γ·τ; comprimento contraído = L/γ.

- Velocidade (fraction of c): `0.8`
- Tempo próprio (years): `10`
- Distância em repouso (light-years): `20`

Entradas da demo `[0.8, 10, 20]` → **Fator de Lorentz γ = 1.66667 γ**.

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```sh
make serve   # http://127.0.0.1:16840
./bin/ara1684 demo
./bin/ara1684 calc exemplo/entrada.json
./bin/ara1684 grafico assets/grafico.svg
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1684","porta":16840}` · `GET /api/demo` · `POST /api/calc` com `{"x":…,"y":…,"z":…}`.

## Testes

```sh
make check   # testes + demo + diff do grafico + exemplo
```
Os testes cobrem a fórmula central, a página trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor, preferência salva) e os três READMEs.

## Privacidade

Local e privado: escuta só em `127.0.0.1:16840`, só biblioteca padrão, zero dependências, sem CDN, sem telemetria, sem conta. A demo é determinística e offline (data de referência fixa 2026-12-18, entradas fictícias).

## Limites honestos

Local e privado: seus dados nunca saem desta máquina. Modelo educacional simplificado — as entradas não são validadas contra instrumentos reais e os resultados carregam a incerteza dos fatores declarados.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
