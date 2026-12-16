<p align="center">
  <img src="assets/demo.gif" width="860" alt="Dashboard azul profundo do ARA 222: seis relógios analógicos de amigos em cidades e fusos diferentes avançando de meia em meia hora, com anel pulsante em quem está atrasado">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Dois relógios em fusos diferentes ligados por um arco de luz azul">
</p>

<h1 align="center">ARA 222 — Amizades à Distância</h1>

<p align="center"><em>Um relógio para cada amigo longe: cadência, rituais e a janela certa para ligar.</em></p>

<p align="center">
  <img src="assets/print.png" width="860" alt="Placar de vínculos e relógios de Priya em Mumbai, Lucas em Toronto, Marina em Lisboa, Tomás na Cidade do México, Kenji em Tóquio e Sofia em Buenos Aires">
</p>

Manter vínculo com quem mora longe é uma conta de **cadência e fuso**:
faz quantos dias que vocês não se falam? Isso já passou do ritmo que
vocês queriam? E, quando der vontade de ligar, que horas são *lá* — e
qual é a janela em que os dois estão acordados e disponíveis? O
**Amizades à Distância** responde às três perguntas com um JSON
simples: você declara sua cidade/fuso e, para cada amigo, cidade,
fuso, último contato, o **ritual** de vocês (a videochamada de
domingo, o áudio de quarta, a carta digital) e a **cadência desejada**
em dias. Ele calcula dias sem contato, atraso, status, pontuação do
vínculo, o relógio de lá, a **janela boa para ligar** (9h–21h no
relógio local dos dois lados) e o **próximo ritual sugerido** — tudo
**na sua máquina**, sem conta, sem nuvem, sem telemetria.

É o agente **222** da família ARA **2xx de Comunicação &
Comunidades**: Go só com a biblioteca padrão. Telefones e e-mails que
você colocar na entrada **nunca voltam inteiros** — só mascarados
(`••••11`, `m•••@exemplo.com`).

## A demonstração

`./bin/ara222 demo` roda os amigos fictícios de
[`exemplo/amizades-exemplo.json`](exemplo/amizades-exemplo.json) com
referência fixa **2026-12-16T18:00:00 em São Paulo (UTC-03:00)** —
sempre os mesmos valores, em qualquer máquina, offline:

| Medida | Valor |
|---|---|
| Vínculos | **6** (2 em dia · 1 vencendo hoje · 2 atrasados · 1 muito atrasado) |
| Pontuação média | **81/100** · média de **32,0 dias** sem contato |
| Mais urgente | **Priya (Mumbai)** — 106 dias sem contato, cadência de 45, **42/100** |
| Próximo ritual | carta digital com novidades com Priya, **hoje (2026-12-16)** |

Os relógios da demo, por urgência: Priya marca **02:30 de amanhã** em
Mumbai (UTC+05:30) e a janela comum é **09:00–12:30 aqui ·
17:30–21:00 lá**; Lucas, em Toronto (16:00), está atrasado há 17 dias
mas é **boa hora para ligar agora**; Marina, em Lisboa, já marca
21:00 — a janela dela (**09:00–18:00 aqui**) fechou por hoje; Tomás,
na Cidade do México, **vence hoje** (14 dias, cadência 14); Kenji, em
Tóquio, está em dia, mas **não tem janela social comum** com São
Paulo (diferença de 12h) — o agente sugere mensagem assíncrona ou uma
exceção combinada de fim de semana; Sofia, em Buenos Aires, falou
ontem e segue em dia.

<p align="center">
  <img src="assets/grafico.svg" width="860" alt="Gráfico gerado pelo próprio ARA 222: dias sem contato de cada amigo contra a marca da cadência desejada">
</p>

## O formato da entrada

```json
{
  "referencia": "2026-12-16T18:00:00",
  "eu": {"nome": "Você", "cidade": "São Paulo", "fuso_offset_horas": -3},
  "amigos": [
    {"nome": "Marina", "cidade": "Lisboa", "fuso_offset_horas": 0,
     "ultimo_contato": "2026-11-28", "cadencia_dias": 14,
     "ritual": "chamada de vídeo no domingo",
     "telefone": "+351 912 000 111", "email": "marina@exemplo.com"}
  ]
}
```

- `referencia`: data/hora no **seu** relógio local (a análise é
  determinística em relação a ela).
- `fuso_offset_horas`: deslocamento em relação ao UTC, múltiplo de
  0,25 (ex.: `-3`, `0`, `5.5` para Mumbai). Horário de verão é
  responsabilidade de quem declara o offset da época.
- `cadencia_dias`: de quantos em quantos dias vocês querem se falar
  (1–365). Status: **em dia**, **vence hoje**, **atrasado** e **muito
  atrasado** (mais que o dobro da cadência). Pontuação: 100 dentro da
  cadência; depois, `100 × cadência ÷ dias sem contato`.
- `telefone`/`email` são opcionais e só aparecem mascarados na saída.

## Como rodar

Requer Go 1.22+ no `PATH` (o lançador compila na primeira chamada).

```sh
./bin/ara222 demo                                   # demonstração determinística
./bin/ara222 analisar exemplo/amizades-exemplo.json # analisa um JSON (saída JSON)
./bin/ara222 serve                                  # dashboard em http://127.0.0.1:2220
./bin/ara222 grafico                                # regrava assets/grafico.svg
./bin/ara222 --version
make check                                          # vet + testes + diff do gráfico + demo + exemplo
```

O dashboard (azul profundo, vidro fosco, neon azul, pílulas de
navegação e números grandes) mostra o placar, um **relógio analógico
por amigo/cidade**, a lista de rituais com a data sugerida, as janelas
de ligação e um editor de JSON para analisar os seus vínculos ali
mesmo.

## API (só 127.0.0.1:2220)

| Rota | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara222","porta":2220}` |
| `GET /api/demo` | análise completa da demonstração |
| `POST /api/analisar` | corpo = JSON de entrada; devolve placar, relógios, janelas e rituais |

## Testes

12 testes (`go test ./...`): placar e urgência da demo, dias/status/
pontuação de cada amigo, relógios e fusos (incl. UTC+05:30), janelas
de ligação (Lisboa, Mumbai, mesmo fuso e o caso sem janela de
Tóquio), próximo ritual, mascaramento de telefone/e-mail, validações
de entrada, determinismo da demo/gráfico e o servidor
(health/demo/POST/página/métodos).

## Privacidade

Local e privado por construção: o servidor escuta só em
`127.0.0.1:2220`, não há rede externa, CDN, conta nem telemetria, e
nenhum dado de amigo sai da máquina. Contatos aparecem sempre
mascarados. Os dados de exemplo são fictícios.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
