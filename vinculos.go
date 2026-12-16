package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Núcleo do ARA 222 — Amizades à Distância.
// Entrada JSON com você (cidade/fuso) e amigos longe (cidade, fuso,
// último contato, ritual e cadência desejada). Calcula dias desde o
// último contato vs. cadência, quem está atrasado, a janela de horário
// boa para ligar considerando os fusos dos dois lados (9h–21h locais
// para ambos), o próximo ritual sugerido e o placar de vínculos.
// Tudo local e determinístico: a data/hora de referência vem da
// entrada; telefones/e-mails são sempre mascarados na saída.

type Eu struct {
	Nome            string   `json:"nome"`
	Cidade          string   `json:"cidade"`
	FusoOffsetHoras *float64 `json:"fuso_offset_horas"`
}

type AmigoEntrada struct {
	Nome            string   `json:"nome"`
	Cidade          string   `json:"cidade"`
	FusoOffsetHoras *float64 `json:"fuso_offset_horas"`
	UltimoContato   string   `json:"ultimo_contato"`
	CadenciaDias    int      `json:"cadencia_dias"`
	Ritual          string   `json:"ritual"`
	Telefone        string   `json:"telefone,omitempty"`
	Email           string   `json:"email,omitempty"`
}

type Entrada struct {
	Referencia string         `json:"referencia"`
	Eu         Eu             `json:"eu"`
	Amigos     []AmigoEntrada `json:"amigos"`
}

type AmigoAnalisado struct {
	Nome              string   `json:"nome"`
	Cidade            string   `json:"cidade"`
	Fuso              string   `json:"fuso"`
	DiferencaHoras    float64  `json:"diferenca_horas"`
	HoraLa            string   `json:"hora_la"`
	DiaLa             string   `json:"dia_la"`
	UltimoContato     string   `json:"ultimo_contato"`
	DiasDesdeContato  int      `json:"dias_desde_ultimo_contato"`
	CadenciaDias      int      `json:"cadencia_dias"`
	AtrasoDias        int      `json:"atraso_dias"`
	Status            string   `json:"status"`
	Pontuacao         int      `json:"pontuacao"`
	Ritual            string   `json:"ritual"`
	ProximoRitual     string   `json:"proximo_ritual_sugerido"`
	ProximoRitualInfo string   `json:"proximo_ritual_info"`
	JanelasLigacao    []string `json:"janelas_ligacao"`
	JanelaResumo      string   `json:"janela_resumo"`
	BomAgora          bool     `json:"bom_para_ligar_agora"`
	ContatoMascarado  string   `json:"contato_mascarado,omitempty"`
}

type Placar struct {
	Total               int     `json:"total_vinculos"`
	EmDia               int     `json:"em_dia"`
	VencendoHoje        int     `json:"vencendo_hoje"`
	Atrasados           int     `json:"atrasados"`
	MuitoAtrasados      int     `json:"muito_atrasados"`
	PontuacaoMedia      int     `json:"pontuacao_media"`
	MediaDiasSemContato float64 `json:"media_dias_sem_contato"`
	MaisUrgente         string  `json:"mais_urgente"`
	ProximoRitual       string  `json:"proximo_ritual"`
}

type Analise struct {
	Referencia string           `json:"referencia"`
	Voce       string           `json:"voce"`
	SuaCidade  string           `json:"sua_cidade"`
	SeuFuso    string           `json:"seu_fuso"`
	Placar     Placar           `json:"placar"`
	Amigos     []AmigoAnalisado `json:"amigos"` // ordenados por urgência
}

const (
	inicioSocialMin = 9 * 60  // 9h local
	fimSocialMin    = 21 * 60 // 21h local
)

var diasSemana = []string{"domingo", "segunda-feira", "terça-feira",
	"quarta-feira", "quinta-feira", "sexta-feira", "sábado"}

func analisar(dados []byte) (*Analise, error) {
	var e Entrada
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	ref, err := parseReferencia(e.Referencia)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(e.Eu.Cidade) == "" {
		return nil, fmt.Errorf("eu.cidade é obrigatório")
	}
	meuOffset := -3.0
	if e.Eu.FusoOffsetHoras != nil {
		meuOffset = *e.Eu.FusoOffsetHoras
	}
	if err := validarOffset("eu.fuso_offset_horas", meuOffset); err != nil {
		return nil, err
	}
	if len(e.Amigos) == 0 {
		return nil, fmt.Errorf("informe ao menos um amigo em amigos[]")
	}
	nomeEu := strings.TrimSpace(e.Eu.Nome)
	if nomeEu == "" {
		nomeEu = "Você"
	}

	vistos := map[string]bool{}
	amigos := make([]AmigoAnalisado, 0, len(e.Amigos))
	for i, a := range e.Amigos {
		rotulo := fmt.Sprintf("amigos[%d]", i)
		if strings.TrimSpace(a.Nome) == "" {
			return nil, fmt.Errorf("%s.nome é obrigatório", rotulo)
		}
		if strings.TrimSpace(a.Cidade) == "" {
			return nil, fmt.Errorf("%s.cidade é obrigatório (%s)", rotulo, a.Nome)
		}
		if a.FusoOffsetHoras == nil {
			return nil, fmt.Errorf("%s.fuso_offset_horas é obrigatório (%s)", rotulo, a.Nome)
		}
		if err := validarOffset(rotulo+".fuso_offset_horas", *a.FusoOffsetHoras); err != nil {
			return nil, err
		}
		if a.CadenciaDias < 1 || a.CadenciaDias > 365 {
			return nil, fmt.Errorf("%s.cadencia_dias deve ficar entre 1 e 365 (%s)", rotulo, a.Nome)
		}
		ultimo, err := time.Parse("2006-01-02", a.UltimoContato)
		if err != nil {
			return nil, fmt.Errorf("%s.ultimo_contato deve ser AAAA-MM-DD (%s)", rotulo, a.Nome)
		}
		refData := time.Date(ref.Year(), ref.Month(), ref.Day(), 0, 0, 0, 0, time.UTC)
		dias := int(refData.Sub(ultimo).Hours() / 24)
		if dias < 0 {
			return nil, fmt.Errorf("%s.ultimo_contato está no futuro em relação à referência (%s)", rotulo, a.Nome)
		}
		chave := strings.ToLower(strings.TrimSpace(a.Nome)) + "|" + strings.ToLower(strings.TrimSpace(a.Cidade))
		if vistos[chave] {
			return nil, fmt.Errorf("amigo duplicado: %s em %s", a.Nome, a.Cidade)
		}
		vistos[chave] = true

		amigos = append(amigos, analisarAmigo(a, ref, refData, meuOffset, dias))
	}

	// Urgência: maior atraso primeiro; desempate por dias sem contato e nome.
	sort.SliceStable(amigos, func(i, j int) bool {
		if amigos[i].AtrasoDias != amigos[j].AtrasoDias {
			return amigos[i].AtrasoDias > amigos[j].AtrasoDias
		}
		if amigos[i].DiasDesdeContato != amigos[j].DiasDesdeContato {
			return amigos[i].DiasDesdeContato > amigos[j].DiasDesdeContato
		}
		return amigos[i].Nome < amigos[j].Nome
	})

	placar := Placar{Total: len(amigos)}
	somaPontos, somaDias := 0, 0
	for _, a := range amigos {
		somaPontos += a.Pontuacao
		somaDias += a.DiasDesdeContato
		switch a.Status {
		case "em dia":
			placar.EmDia++
		case "vence hoje":
			placar.VencendoHoje++
		case "atrasado":
			placar.Atrasados++
		case "muito atrasado":
			placar.MuitoAtrasados++
		}
	}
	placar.PontuacaoMedia = int(math.Round(float64(somaPontos) / float64(len(amigos))))
	placar.MediaDiasSemContato = math.Round(float64(somaDias)/float64(len(amigos))*10) / 10
	urgente := amigos[0]
	placar.MaisUrgente = fmt.Sprintf("%s (%s) — %s", urgente.Nome, urgente.Cidade, urgente.Status)
	placar.ProximoRitual = fmt.Sprintf("%s com %s em %s", urgente.Ritual, urgente.Nome, urgente.ProximoRitual)

	return &Analise{
		Referencia: ref.Format("2006-01-02T15:04:05"),
		Voce:       nomeEu,
		SuaCidade:  e.Eu.Cidade,
		SeuFuso:    formatarOffset(meuOffset),
		Placar:     placar,
		Amigos:     amigos,
	}, nil
}

func analisarAmigo(a AmigoEntrada, ref, refData time.Time, meuOffset float64, dias int) AmigoAnalisado {
	offset := *a.FusoOffsetHoras
	diff := offset - meuOffset
	atraso := dias - a.CadenciaDias
	if atraso < 0 {
		atraso = 0
	}
	status := "em dia"
	switch {
	case dias > 2*a.CadenciaDias:
		status = "muito atrasado"
	case dias > a.CadenciaDias:
		status = "atrasado"
	case dias == a.CadenciaDias:
		status = "vence hoje"
	}
	pontuacao := 100
	if dias > a.CadenciaDias {
		pontuacao = int(math.Round(100 * float64(a.CadenciaDias) / float64(dias)))
	}
	ritual := strings.TrimSpace(a.Ritual)
	if ritual == "" {
		ritual = "ligação de conversa"
	}
	ultimo, _ := time.Parse("2006-01-02", a.UltimoContato)
	devida := ultimo.AddDate(0, 0, a.CadenciaDias)
	sugerida := devida
	info := fmt.Sprintf("cadência vence em %s (%s)", devida.Format("2006-01-02"), diasSemana[devida.Weekday()])
	if devida.Before(refData) {
		sugerida = refData
		info = fmt.Sprintf("já venceu em %s — sugira hoje, sem esperar o próximo ciclo", devida.Format("2006-01-02"))
	} else if devida.Equal(refData) {
		info = "vence hoje — o ritual é hoje"
	}

	// Hora lá: relógio de parede da referência deslocado pela diferença.
	minutosRef := ref.Hour()*60 + ref.Minute()
	minutosLaTotal := minutosRef + int(math.Round(diff*60))
	diaLa := "hoje lá"
	minutosLa := ((minutosLaTotal % 1440) + 1440) % 1440
	switch {
	case minutosLaTotal >= 1440:
		diaLa = "amanhã lá"
	case minutosLaTotal < 0:
		diaLa = "ontem lá"
	}

	janelas := janelasLigacao(diff, a.Cidade)
	resumo := ""
	if len(janelas) == 0 {
		resumo = "sem janela social comum (9h–21h dos dois lados) — prefira mensagem assíncrona ou combine uma exceção de fim de semana"
	} else {
		resumo = strings.Join(janelas, "; ")
	}
	bomAgora := dentroSocial(minutosRef) && dentroSocial(minutosLa)

	contatos := []string{}
	if strings.TrimSpace(a.Telefone) != "" {
		contatos = append(contatos, mascararTelefone(a.Telefone))
	}
	if strings.TrimSpace(a.Email) != "" {
		contatos = append(contatos, mascararEmail(a.Email))
	}

	return AmigoAnalisado{
		Nome: a.Nome, Cidade: a.Cidade, Fuso: formatarOffset(offset),
		DiferencaHoras: diff, HoraLa: formatarMinutos(minutosLa), DiaLa: diaLa,
		UltimoContato: a.UltimoContato, DiasDesdeContato: dias,
		CadenciaDias: a.CadenciaDias, AtrasoDias: atraso, Status: status,
		Pontuacao: pontuacao, Ritual: ritual,
		ProximoRitual: sugerida.Format("2006-01-02"), ProximoRitualInfo: info,
		JanelasLigacao: janelas, JanelaResumo: resumo, BomAgora: bomAgora,
		ContatoMascarado: strings.Join(contatos, " · "),
	}
}

func dentroSocial(minutos int) bool {
	return minutos >= inicioSocialMin && minutos < fimSocialMin
}

// janelasLigacao varre o dia (minuto a minuto, no seu relógio) e devolve
// os intervalos em que os dois lados estão entre 9h e 21h locais.
func janelasLigacao(diffHoras float64, cidade string) []string {
	diffMin := int(math.Round(diffHoras * 60))
	ok := make([]bool, 1440)
	for m := 0; m < 1440; m++ {
		la := ((m+diffMin)%1440 + 1440) % 1440
		ok[m] = dentroSocial(m) && dentroSocial(la)
	}
	janelas := []string{}
	for m := 0; m < 1440; {
		if !ok[m] {
			m++
			continue
		}
		inicio := m
		for m < 1440 && ok[m] {
			m++
		}
		fim := m // exclusivo; pode ser 1440
		janelas = append(janelas, fmt.Sprintf("%s–%s aqui · %s–%s em %s",
			formatarMinutos(inicio), formatarMinutos(fim%1440),
			formatarMinutos(mod1440(inicio+diffMin)), formatarMinutos(mod1440(fim+diffMin)), cidade))
	}
	if janelas == nil {
		return []string{}
	}
	return janelas
}

func mod1440(m int) int { return ((m % 1440) + 1440) % 1440 }

func formatarMinutos(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func formatarOffset(h float64) string {
	sinal := "+"
	if h < 0 {
		sinal = "-"
		h = -h
	}
	horas := int(h)
	mins := int(math.Round((h - float64(horas)) * 60))
	if mins == 60 {
		horas++
		mins = 0
	}
	return fmt.Sprintf("UTC%s%02d:%02d", sinal, horas, mins)
}

func validarOffset(campo string, h float64) error {
	if h < -12 || h > 14 {
		return fmt.Errorf("%s deve ficar entre -12 e +14 horas", campo)
	}
	if math.Abs(h*4-math.Round(h*4)) > 1e-9 {
		return fmt.Errorf("%s deve ser múltiplo de 0,25 hora (ex.: -3, 0, 5.5)", campo)
	}
	return nil
}

func parseReferencia(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("referencia é obrigatória (ex.: 2026-12-16T18:00:00, no seu relógio local)")
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			if layout == "2006-01-02" {
				t = t.Add(18 * time.Hour)
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("referencia inválida: %q (use AAAA-MM-DDTHH:MM:SS)", s)
}

// mascararTelefone mantém só os 2 últimos dígitos: ••••11
func mascararTelefone(tel string) string {
	digitos := []rune{}
	for _, r := range tel {
		if unicode.IsDigit(r) {
			digitos = append(digitos, r)
		}
	}
	if len(digitos) <= 2 {
		return "••••"
	}
	return "••••" + string(digitos[len(digitos)-2:])
}

// mascararEmail mantém a 1ª letra e o domínio: m•••@exemplo.com
func mascararEmail(email string) string {
	email = strings.TrimSpace(email)
	partes := strings.SplitN(email, "@", 2)
	if len(partes) != 2 || partes[0] == "" {
		return "••••"
	}
	r := []rune(partes[0])
	return string(r[0]) + "•••@" + partes[1]
}
