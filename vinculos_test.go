package main

import (
	"strings"
	"testing"
)

func entradaJSON(amigos string) []byte {
	return []byte(`{"referencia":"2026-12-16T18:00:00","eu":{"nome":"Você","cidade":"São Paulo","fuso_offset_horas":-3},"amigos":[` + amigos + `]}`)
}

func TestDemoPlacarEUrgencia(t *testing.T) {
	a := demoAnalise()
	p := a.Placar
	if p.Total != 6 || p.EmDia != 2 || p.VencendoHoje != 1 || p.Atrasados != 2 || p.MuitoAtrasados != 1 {
		t.Fatalf("placar inesperado: %+v", p)
	}
	if p.PontuacaoMedia != 81 || p.MediaDiasSemContato != 32.0 {
		t.Fatalf("médias inesperadas: %+v", p)
	}
	if a.Amigos[0].Nome != "Priya" || a.Amigos[0].AtrasoDias != 61 {
		t.Fatalf("mais urgente deveria ser Priya com 61 dias de atraso: %+v", a.Amigos[0])
	}
	if !strings.Contains(p.MaisUrgente, "Priya") {
		t.Fatalf("mais_urgente: %s", p.MaisUrgente)
	}
}

func TestDiasStatusEPontuacao(t *testing.T) {
	a := demoAnalise()
	porNome := map[string]AmigoAnalisado{}
	for _, m := range a.Amigos {
		porNome[m.Nome] = m
	}
	casos := []struct {
		nome   string
		dias   int
		status string
		pontos int
	}{
		{"Marina", 18, "atrasado", 78},
		{"Kenji", 6, "em dia", 100},
		{"Sofia", 1, "em dia", 100},
		{"Lucas", 47, "atrasado", 64},
		{"Priya", 106, "muito atrasado", 42},
		{"Tomás", 14, "vence hoje", 100},
	}
	for _, c := range casos {
		m := porNome[c.nome]
		if m.DiasDesdeContato != c.dias || m.Status != c.status || m.Pontuacao != c.pontos {
			t.Errorf("%s: %+v, esperado %d dias/%s/%d", c.nome, m, c.dias, c.status, c.pontos)
		}
	}
}

func TestRelogiosEFusos(t *testing.T) {
	a := demoAnalise()
	porNome := map[string]AmigoAnalisado{}
	for _, m := range a.Amigos {
		porNome[m.Nome] = m
	}
	if m := porNome["Marina"]; m.HoraLa != "21:00" || m.DiaLa != "hoje lá" || m.Fuso != "UTC+00:00" {
		t.Errorf("Marina: %+v", m)
	}
	if m := porNome["Kenji"]; m.HoraLa != "06:00" || m.DiaLa != "amanhã lá" {
		t.Errorf("Kenji: %+v", m)
	}
	if m := porNome["Priya"]; m.HoraLa != "02:30" || m.Fuso != "UTC+05:30" || m.DiferencaHoras != 8.5 {
		t.Errorf("Priya: %+v", m)
	}
}

func TestJanelasLigacao(t *testing.T) {
	// Lisboa (+3h de diferença): 9h–18h aqui = 12h–21h lá.
	j := janelasLigacao(3, "Lisboa")
	if len(j) != 1 || j[0] != "09:00–18:00 aqui · 12:00–21:00 em Lisboa" {
		t.Fatalf("janela Lisboa: %v", j)
	}
	// Tóquio (+12h): nenhuma janela social comum.
	if j := janelasLigacao(12, "Tóquio"); len(j) != 0 {
		t.Fatalf("janela Tóquio deveria ser vazia: %v", j)
	}
	// Mumbai (+8,5h): 9h–12h30 aqui = 17h30–21h lá.
	j = janelasLigacao(8.5, "Mumbai")
	if len(j) != 1 || j[0] != "09:00–12:30 aqui · 17:30–21:00 em Mumbai" {
		t.Fatalf("janela Mumbai: %v", j)
	}
	// Mesmo fuso: 9h–21h dos dois lados.
	j = janelasLigacao(0, "Buenos Aires")
	if len(j) != 1 || !strings.HasPrefix(j[0], "09:00–21:00 aqui") {
		t.Fatalf("janela mesmo fuso: %v", j)
	}
}

func TestProximoRitualSugerido(t *testing.T) {
	a := demoAnalise()
	porNome := map[string]AmigoAnalisado{}
	for _, m := range a.Amigos {
		porNome[m.Nome] = m
	}
	if m := porNome["Priya"]; m.ProximoRitual != "2026-12-16" {
		t.Errorf("atrasada: ritual sugerido hoje, veio %s", m.ProximoRitual)
	}
	if m := porNome["Kenji"]; m.ProximoRitual != "2026-12-31" {
		t.Errorf("em dia: próximo ritual na cadência, veio %s", m.ProximoRitual)
	}
	if m := porNome["Tomás"]; m.ProximoRitual != "2026-12-16" || !strings.Contains(m.ProximoRitualInfo, "hoje") {
		t.Errorf("vence hoje: %+v", m)
	}
}

func TestMascaramento(t *testing.T) {
	if got := mascararTelefone("+351 912 000 111"); got != "••••11" {
		t.Fatalf("telefone: %s", got)
	}
	if got := mascararEmail("marina@exemplo.com"); got != "m•••@exemplo.com" {
		t.Fatalf("email: %s", got)
	}
	demo := rodarDemo()
	if strings.Contains(demo, "912 000") || strings.Contains(demo, "marina@exemplo") {
		t.Fatalf("demo vazou contato sem máscara")
	}
	if !strings.Contains(demo, "••••11") {
		t.Fatalf("demo deveria mostrar contato mascarado")
	}
}

func TestValidacoes(t *testing.T) {
	casos := map[string][]byte{
		"sem amigos":        entradaJSON(``),
		"cadencia zero":     entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"2026-12-01","cadencia_dias":0}`),
		"fuso fora":         entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":20,"ultimo_contato":"2026-12-01","cadencia_dias":7}`),
		"fuso sem quarto":   entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":1.1,"ultimo_contato":"2026-12-01","cadencia_dias":7}`),
		"contato futuro":    entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"2027-01-01","cadencia_dias":7}`),
		"data ruim":         entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"01/12/2026","cadencia_dias":7}`),
		"duplicado":         entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"2026-12-01","cadencia_dias":7},{"nome":"a","cidade":"x","fuso_offset_horas":1,"ultimo_contato":"2026-12-01","cadencia_dias":7}`),
		"sem referencia":    []byte(`{"eu":{"cidade":"São Paulo"},"amigos":[{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"2026-12-01","cadencia_dias":7}]}`),
		"campo estranho":    entradaJSON(`{"nome":"A","cidade":"X","fuso_offset_horas":0,"ultimo_contato":"2026-12-01","cadencia_dias":7,"token":"segredo"}`),
		"json quebrado":     []byte(`{`),
		"sem fuso do amigo": entradaJSON(`{"nome":"A","cidade":"X","ultimo_contato":"2026-12-01","cadencia_dias":7}`),
	}
	for nome, dados := range casos {
		if _, err := analisar(dados); err == nil {
			t.Errorf("%s: esperava erro", nome)
		}
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 {
		t.Fatal("grafico não determinístico")
	}
	for _, trecho := range []string{"Priya", "106d / 45d", "#04102e", "81/100"} {
		if !strings.Contains(g1, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
