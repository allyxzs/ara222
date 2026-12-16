package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// Demo determinística offline: amigos fictícios de exemplo/, referência
// fixa 2026-12-16T18:00:00 em São Paulo (UTC-03:00).

//go:embed exemplo/amizades-exemplo.json
var exemploJSON []byte

func demoAnalise() *Analise {
	a, err := analisar(exemploJSON)
	if err != nil {
		panic("exemplo inválido: " + err.Error())
	}
	return a
}

func rodarDemo() string {
	a := demoAnalise()
	p := a.Placar
	var b strings.Builder
	b.WriteString("ARA 222 — Amizades à Distância · relógios de quem mora longe\n")
	fmt.Fprintf(&b, "Referência fixa: %s em %s (%s) · dados fictícios, offline\n\n",
		a.Referencia, a.SuaCidade, a.SeuFuso)
	fmt.Fprintf(&b, "Placar de vínculos: %d amigos · %d em dia · %d vencendo hoje · %d atrasados · %d muito atrasados\n",
		p.Total, p.EmDia, p.VencendoHoje, p.Atrasados, p.MuitoAtrasados)
	fmt.Fprintf(&b, "Pontuação média %d/100 · média de %.1f dias sem contato\n",
		p.PontuacaoMedia, p.MediaDiasSemContato)
	fmt.Fprintf(&b, "Mais urgente: %s\nPróximo ritual: %s\n\n", p.MaisUrgente, p.ProximoRitual)
	b.WriteString("Relógios e rituais (por urgência):\n")
	for _, m := range a.Amigos {
		rotuloDias := "dias"
		if m.DiasDesdeContato == 1 {
			rotuloDias = "dia"
		}
		fmt.Fprintf(&b, "  %-7s %-18s %s (%s, %s) · %d %s sem contato (cadência %d) · %s · %d/100\n",
			m.Nome, m.Cidade, m.HoraLa, m.DiaLa, m.Fuso,
			m.DiasDesdeContato, rotuloDias, m.CadenciaDias, m.Status, m.Pontuacao)
		fmt.Fprintf(&b, "          ritual: %s → sugerido %s (%s)\n",
			m.Ritual, m.ProximoRitual, m.ProximoRitualInfo)
		bom := "não é boa hora agora"
		if m.BomAgora {
			bom = "boa hora para ligar agora"
		}
		fmt.Fprintf(&b, "          janela: %s · %s\n", m.JanelaResumo, bom)
		if m.ContatoMascarado != "" {
			fmt.Fprintf(&b, "          contato (mascarado): %s\n", m.ContatoMascarado)
		}
	}
	b.WriteString("\nJanela social considerada: 9h–21h no relógio local dos dois lados.\n")
	b.WriteString("Nenhum dado saiu desta máquina: telefones e e-mails só aparecem mascarados.\n")
	return b.String()
}
