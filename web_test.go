package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara222" || corpo["porta"] != float64(2220) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	if a.Placar.Total != 6 || a.Amigos[0].Nome != "Priya" {
		t.Fatalf("demo inesperada: %+v", a.Placar)
	}
	if strings.Contains(rec.Body.String(), "912 000") {
		t.Fatal("API vazou telefone sem máscara")
	}
}

func TestAPIAnalisar(t *testing.T) {
	corpo := `{"referencia":"2026-12-16T10:00:00","eu":{"cidade":"São Paulo","fuso_offset_horas":-3},"amigos":[{"nome":"Ana","cidade":"Lisboa","fuso_offset_horas":0,"ultimo_contato":"2026-12-09","cadencia_dias":7,"ritual":"videochamada","telefone":"+351 900 000 777"}]}`
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var a Analise
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatal(err)
	}
	m := a.Amigos[0]
	if m.Status != "vence hoje" || m.HoraLa != "13:00" || !m.BomAgora || m.ContatoMascarado != "••••77" {
		t.Fatalf("análise inesperada: %+v", m)
	}
}

func TestPaginaEMetodos(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for _, trecho := range []string{"Amizades à Distância", "Relógios", "Rituais", "Janela de ligação", "2220"} {
		if !strings.Contains(rec.Body.String(), trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/health deveria dar 405, deu %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(`{`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON ruim deveria dar 400, deu %d", rec.Code)
	}
}
