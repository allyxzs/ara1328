# ARA 1328 · Traditional Music Explorer

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> A living score that discovers connections and curiosities in traditional music.

Family ARA 13xx · Culture, Memory & Future. Local and private, standard library only, zero dependencies.

## What it does

ARA 1328 discovers connections and curiosities in traditional music. The web interface is complete in English, Portuguese and Spanish (EN/PT/ES selector, preference saved in localStorage, English by default). The same core powers the CLI, the JSON API and the page, always on `127.0.0.1:13280`.

Input format: items with name, type, region, instruments (array) and themes (array). See [`exemplo/items.json`](exemplo/items.json).

## Offline demo (real output)

```console
$ ./bin/ara1328 demo
{
  "agente": "ara1328",
  "referenceDate": "2026-12-17",
  "summary": {
    "items": 8,
    "connections": 14,
    "hubs": 5,
    "isolated": 0,
    "regions": 8,
    "avgDegree": 9.7
  },
  "items": [
    {
      "name": "Fandango Caiçara",
      "detail": "dança · Paraná · viola, rabeca, adufo",
      "score": 100
    },
    {
      "name": "Congada do Rosário",
      "detail": "festa · Minas Gerais · caixa, cuíca, viola",
      "score": 93.3
    },
  ... (full JSON in the demo command)
```

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## How to run

```sh
./bin/ara1328 demo
./bin/ara1328 explore exemplo/items.json
./bin/ara1328 grafico assets/grafico.svg
./bin/ara1328 serve        # http://127.0.0.1:13280/
./bin/ara1328 --version
make check
```

Language: Go (standard library only). CLI accepts `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1328","porta":13280}`
- `GET /api/demo` → deterministic offline demo as JSON
- `POST /api/explore` → same JSON as the `explore` command

## Tests

`make check` runs the test suite (including trilingual UI/README checks), regenerates the chart and diffs it byte for byte, and runs the demo and the example command.

## Privacy

Local and private: binds only to `127.0.0.1:13280`, no external network, no CDN, no telemetry, no accounts. Your collection data never leaves this machine.

## Honest limits

It reasons only over the JSON you provide. It does not fetch catalogs, audio, rights databases or official sources, and it does not verify ownership, authenticity or cultural attribution. Scores are transparent heuristics for organizing your own collection — confirm rights and context with the people and institutions involved before publishing or reusing any material.

## License

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
