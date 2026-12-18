# ARA 1928 — Chocolate Tasting Notebook

[English](README.md) · [Português](README.pt-BR.md) · **[Español](README.es.md)**

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1928 logo" width="96">

> Origen, porcentaje y cinco notas honestas — tu paladar, organizado.

## Qué hace

Chocolate Tasting Notebook convierte notas de cata 0–10 (aroma, acidez, amargor, astringencia, final) más el porcentaje de cacao en una puntuación general ponderada, nombra el rasgo dominante de cada barra, clasifica tu cuaderno y sugiere una dirección de maridaje para la líder.

- Puntuación general ponderada (aroma y final pesan más, astringencia penalizada)
- Perfil de rasgo dominante por barra y sugerencia de maridaje para la líder
- Porcentaje de cacao siempre a la vista, nunca confundido con calidad
- Panel, CLI y API JSON local trilingües EN/PT/ES; cero dependencias

Demo offline determinista (datos ficticios fijos):

```bash
./bin/ara1928 demo
```

```json
{
  "verdict": "floral",
  "pairing": "delicate tea",
  "kpis": [
    "Venezuela Chuao",
    "71.5",
    "4"
  ],
  "items": [
    {
      "label": "Venezuela Chuao",
      "value": "71.5",
      "sub": "68% cacao · aroma 10 · acidity 5 · bitterness 4 · astringency 2 · finish 10",
      "level": 72,
      "score": 71.5,
      "dominantTrait": "aroma"
  ...
}
```

Captura del panel local:

![print](assets/print.png)

Gráfico generado por la propia herramienta (comando `grafico`, reproducible byte a byte):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1928 --version
./bin/ara1928 demo
./bin/ara1928 tasting exemplo/origins.json
./bin/ara1928 grafico assets/grafico.svg
./bin/ara1928 serve   # http://127.0.0.1:19280
```

Luego abre el panel, o llama a la API:

```bash
curl http://127.0.0.1:19280/api/health
curl http://127.0.0.1:19280/api/demo
curl -X POST http://127.0.0.1:19280/api/tasting -H 'content-type: application/json' -d @exemplo/origins.json
```

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara1928","porta":19280}`
- `GET /api/demo` → deterministic demo result
- `POST /api/tasting` → analysis of the JSON you send (see `exemplo/origins.json`)

## Pruebas

```bash
make check
```

## Privacidad

Todo se ejecuta en tu máquina, enlazado solo a `127.0.0.1`. Sin cuentas, sin telemetría, sin llamadas de red externas, cero dependencias (solo biblioteca estándar).

## Límites honestos

Límites honestos: las puntuaciones son tus notas de cata de 0–10 — paladares, lotes y almacenamiento varían, y el carácter del origen es una tendencia, no una garantía. El porcentaje de cacao por sí solo no significa calidad. Atención a la cafeína/teobromina y alergias si te importan; este cuaderno no evalúa efectos en la salud.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
