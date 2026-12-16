# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 222 — Amizades à Distância (Go, só biblioteca
  padrão), da família 2xx de Comunicação & Comunidades.
- Entrada JSON com você (cidade/fuso) e amigos longe (cidade, fuso
  offset, último contato, ritual e cadência desejada em dias).
- Cálculo de dias sem contato vs. cadência, atraso, status (em dia /
  vence hoje / atrasado / muito atrasado), pontuação do vínculo,
  relógio de lá (hoje/amanhã/ontem), janela boa para ligar com 9h–21h
  locais dos dois lados (incl. caso sem janela comum), próximo ritual
  sugerido e placar de vínculos ordenado por urgência.
- Telefones e e-mails sempre mascarados na saída (••••11,
  m•••@exemplo.com); campos desconhecidos rejeitados.
- CLI `demo` (determinística, referência fixa 2026-12-16T18:00:00 em
  São Paulo), `analisar`, `grafico`, `serve`, `versao`/`--version` e
  `help`.
- Dashboard em `127.0.0.1:2220`: azul profundo, vidro fosco, neon
  azul, pílulas de navegação, números grandes e um relógio analógico
  por amigo/cidade; API `GET /api/health`, `GET /api/demo` e
  `POST /api/analisar`.
- Assets: logo SVG, print/GIF da UI via PIL e gráfico SVG gerado pelo
  próprio código, determinístico byte a byte.
