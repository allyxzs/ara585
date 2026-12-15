package main

import (
	"strings"
	"testing"
)

func TestAnaliseDemo(t *testing.T) {
	r, err := Analisar(FazendaDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.VagasTotal != 46 || r.ReservadasTotal != 32 || r.OcupacaoRoteiros != 69.6 {
		t.Fatalf("roteiros: %+v", r)
	}
	if r.RoteirosLotados != 1 || !r.Roteiros[1].Lotado {
		t.Fatalf("lotados: %+v", r.Roteiros)
	}
	if r.ReceitaRoteiros != 2220 || r.PotencialRoteiros != 3240 {
		t.Fatalf("receita roteiros: %v de %v", r.ReceitaRoteiros, r.PotencialRoteiros)
	}
	// dezembro: Ordenha, Colheita e Cavalo em alta; Cafezal não
	if len(r.EmAltaNoMes) != 3 || r.Roteiros[0].EmAltaNoMes {
		t.Fatalf("alta no mês: %v", r.EmAltaNoMes)
	}
	if r.OcupacaoHospedagem != 53.3 || r.ReceitaHospedagem != 13830 {
		t.Fatalf("hospedagem: %v%% %v", r.OcupacaoHospedagem, r.ReceitaHospedagem)
	}
	if r.ProximaReserva == nil || r.ProximaReserva.Experiencia != "Trilha do Cafezal" || r.ProximaReserva.DiasAte != 3 {
		t.Fatalf("próxima reserva: %+v", r.ProximaReserva)
	}
	if r.ReservasFuturas != 3 || r.PessoasFuturas != 12 {
		t.Fatalf("reservas futuras: %d (%d pessoas)", r.ReservasFuturas, r.PessoasFuturas)
	}
}

func TestErrosDeRegistro(t *testing.T) {
	f := FazendaDemo()
	f.Roteiros[0].Reservadas = 99
	if _, err := Analisar(f, DataDemo); err == nil {
		t.Fatal("reservadas acima das vagas deveria dar erro")
	}
	f = FazendaDemo()
	f.Hospedagem[0].NoitesOcupadas = 31
	if _, err := Analisar(f, DataDemo); err == nil {
		t.Fatal("noites ocupadas acima das disponíveis deveria dar erro")
	}
	f = FazendaDemo()
	f.Roteiros[0].MesesAlta = []int{13}
	if _, err := Analisar(f, DataDemo); err == nil {
		t.Fatal("mês 13 deveria dar erro")
	}
	if _, err := Analisar(FazendaDemo(), "15/12/2026"); err == nil {
		t.Fatal("data de referência inválida deveria dar erro")
	}
}

func TestEstimativa(t *testing.T) {
	total, porPessoa, err := EstimativaHospedagem(280, 3, 4, 60)
	if err != nil || total != 900 || porPessoa != 225 {
		t.Fatalf("estimativa: %v %v %v", total, porPessoa, err)
	}
	if _, _, err := EstimativaHospedagem(280, 0, 4, 60); err == nil {
		t.Fatal("zero noites deveria dar erro")
	}
	if BRL(13830) != "R$ 13.830,00" || BRL(80) != "R$ 80,00" {
		t.Fatalf("BRL: %s %s", BRL(13830), BRL(80))
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"Ocupação dos roteiros: 69.6% (32/46)", "LOTADO", "Ocupação da hospedagem: 53.3%", "daqui a 3 dias"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "Trilha do Cafezal") || !strings.Contains(g, "100.0% lotado") {
		t.Fatal("gráfico inesperado")
	}
}
