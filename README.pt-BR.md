# ARA 1328 · Explorador de Música Tradicional

**English** · [Português](README.pt-BR.md) · [Español](README.es.md) — [README.md](README.md)

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> Uma partitura viva que descobre conexões e curiosidades de música tradicional.

Família ARA 13xx · Cultura, Memória & Futuro. Local e privado, só biblioteca padrão, zero dependências.

## O que faz

ARA 1328 descobre conexões e curiosidades de música tradicional. The web interface is complete in English, Portuguese and Spanish (EN/PT/ES selector, preference saved in localStorage, English by default). The same core powers the CLI, the JSON API and the page, always on `127.0.0.1:13280`.

Formato de entrada: itens com name, type, region, instruments (lista) e themes (lista). See [`exemplo/items.json`](exemplo/items.json).

## Demo offline (saída real)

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

## Print da interface

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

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

## Testes

`make check` runs the test suite (including trilingual UI/README checks), regenerates the chart and diffs it byte for byte, and runs the demo and the example command.

## Privacidade

Local and private: binds only to `127.0.0.1:13280`, no external network, no CDN, no telemetry, no accounts. Your collection data never leaves this machine.

## Limites honestos

Ele raciocina apenas sobre o JSON que você fornece. Não busca catálogos, áudios, bases de direitos nem fontes oficiais, e não verifica titularidade, autenticidade ou atribuição cultural. As pontuações são heurísticas transparentes para organizar seu próprio acervo — confirme direitos e contexto com as pessoas e instituições envolvidas antes de publicar ou reutilizar qualquer material.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
