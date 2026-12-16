package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 222 — Amizades à Distância
Relógios de quem mora longe: cadência, rituais e a janela certa para ligar.

Uso:
  ara222 demo                          ensaio determinístico offline (amigos fictícios)
  ara222 analisar <arquivo.json>       analisa seus vínculos (ex.: exemplo/amizades-exemplo.json)
  ara222 serve [porta]                 dashboard web em http://127.0.0.1:2220
  ara222 grafico [arquivo]             gráfico SVG da demo (padrão: assets/grafico.svg)
  ara222 versao                        mostra a versão
  ara222 help                          esta ajuda

Entrada JSON: referencia (seu relógio local), eu{cidade,fuso_offset_horas}
e amigos[] com nome, cidade, fuso_offset_horas, ultimo_contato,
cadencia_dias e ritual. Telefones/e-mails aparecem sempre mascarados.
Tudo local: nenhuma rede externa, nenhuma conta, nenhuma telemetria.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 222 Amizades à Distância %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar":
		if err := comandoAnalisar(args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 2220
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func comandoAnalisar(args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("informe um arquivo JSON (ex.: exemplo/amizades-exemplo.json)")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	analise, err := analisar(dados)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(analise)
}
