# ARA 1328 · Explorador de Música Tradicional

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Una partitura viva que descubre conexiones y curiosidades de música tradicional.

Familia ARA 13xx · Cultura, Memoria y Futuro. Local y privado, solo biblioteca estándar, cero dependencias.

## Qué hace

ARA 1328 descubre conexiones y curiosidades de música tradicional. The web interface is complete in English, Portuguese and Spanish (EN/PT/ES selector, preference saved in localStorage, English by default). The same core powers the CLI, the JSON API and the page, always on `127.0.0.1:13280`.

Formato de entrada: elementos con name, type, region, instruments (lista) y themes (lista). See [`exemplo/items.json`](exemplo/items.json).

## Demo sin conexión (salida real)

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

## Captura de la interfaz

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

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

## Pruebas

`make check` runs the test suite (including trilingual UI/README checks), regenerates the chart and diffs it byte for byte, and runs the demo and the example command.

## Privacidad

Local and private: binds only to `127.0.0.1:13280`, no external network, no CDN, no telemetry, no accounts. Your collection data never leaves this machine.

## Límites honestos

Razona solo sobre el JSON que proporcionas. No busca catálogos, audios, bases de derechos ni fuentes oficiales, y no verifica titularidad, autenticidad ni atribución cultural. Las puntuaciones son heurísticas transparentes para organizar tu propio acervo: confirma derechos y contexto con las personas e instituciones involucradas antes de publicar o reutilizar cualquier material.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
