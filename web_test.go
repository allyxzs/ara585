package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara585" || health["porta"] != float64(5850) {
		t.Fatalf("health: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var demo struct {
		Resumo Resumo `json:"resumo"`
	}
	json.NewDecoder(resp.Body).Decode(&demo)
	if demo.Resumo.OcupacaoRoteiros != 69.6 || demo.Resumo.RoteirosLotados != 1 {
		t.Fatalf("resumo demo: %+v", demo.Resumo)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	for _, trecho := range []string{"Mapa da trilha", "plaquinha", "Hospedagem simples"} {
		if !strings.Contains(string(corpo), trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestAPIEstimativaEAnalisar(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/api/estimativa", "application/json",
		strings.NewReader(`{"precoNoite":280,"noites":3,"hospedes":4,"taxaLimpeza":60}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("estimativa: %v %v", resp, err)
	}
	var est map[string]any
	json.NewDecoder(resp.Body).Decode(&est)
	if est["total"] != float64(900) || est["porPessoa"] != float64(225) {
		t.Fatalf("estimativa: %v", est)
	}

	corpo := `{"fazenda":{"fazenda":"Sítio Teste","roteiros":[{"nome":"Trilha","vagas":10,"reservadas":5,"preco":50,"duracaoH":2,"mesesAlta":[12]}],"hospedagem":[],"reservas":[]},"referencia":"2026-12-15"}`
	resp, err = http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("analisar: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	if resumo.OcupacaoRoteiros != 50 || len(resumo.EmAltaNoMes) != 1 {
		t.Fatalf("analisar: %+v", resumo)
	}
}
