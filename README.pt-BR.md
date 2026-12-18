# ARA 1928 — Chocolate Tasting Notebook

[English](README.md) · **[Português](README.pt-BR.md)** · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1928 logo" width="96">

> Origem, percentual e cinco notas honestas — seu paladar, organizado.

## O que faz

O Chocolate Tasting Notebook transforma notas de degustação 0–10 (aroma, acidez, amargor, adstringência, final) mais o percentual de cacau numa pontuação geral ponderada, nomeia o traço dominante de cada barra, ranqueia seu caderno e sugere uma direção de harmonização para a líder.

- Pontuação geral ponderada (aroma e final pesam mais, adstringência penalizada)
- Perfil de traço dominante por barra e sugestão de harmonização para a líder
- Percentual de cacau sempre à vista, nunca confundido com qualidade
- Painel, CLI e API JSON local trilíngues EN/PT/ES; zero dependências

Demo offline determinística (dados fictícios fixos):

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

Print do painel local:

![print](assets/print.png)

Gráfico gerado pela própria ferramenta (comando `grafico`, reproduzível byte a byte):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1928 --version
./bin/ara1928 demo
./bin/ara1928 tasting exemplo/origins.json
./bin/ara1928 grafico assets/grafico.svg
./bin/ara1928 serve   # http://127.0.0.1:19280
```

Depois abra o painel, ou chame a API:

```bash
curl http://127.0.0.1:19280/api/health
curl http://127.0.0.1:19280/api/demo
curl -X POST http://127.0.0.1:19280/api/tasting -H 'content-type: application/json' -d @exemplo/origins.json
```

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara1928","porta":19280}`
- `GET /api/demo` → deterministic demo result
- `POST /api/tasting` → analysis of the JSON you send (see `exemplo/origins.json`)

## Testes

```bash
make check
```

## Privacidade

Tudo roda na sua máquina, ligado só em `127.0.0.1`. Sem contas, sem telemetria, sem chamadas de rede externa, zero dependências (só biblioteca padrão).

## Limites honestos

Limites honestos: as pontuações são suas notas de degustação de 0–10 — paladares, lotes e armazenamento variam, e o caráter da origem é tendência, não garantia. Percentual de cacau sozinho não significa qualidade. Atenção a cafeína/teobromina e alergias se isso importa para você; este caderno não avalia efeitos na saúde.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
