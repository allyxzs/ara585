package main

import "fmt"

// Dados fictícios e fixos da demo (offline, determinística).
const DataDemo = "2026-12-15"

func FazendaDemo() Fazenda {
	return Fazenda{
		Nome: "Fazenda Boa Vista (exemplo)",
		Roteiros: []Roteiro{
			{Nome: "Trilha do Cafezal", Vagas: 12, Reservadas: 9, Preco: 80, DuracaoH: 2.5, MesesAlta: []int{5, 6, 7, 8}},
			{Nome: "Ordenha e Queijo Fresco", Vagas: 8, Reservadas: 8, Preco: 45, DuracaoH: 1.5, MesesAlta: []int{1, 7, 12}},
			{Nome: "Colheita na Horta", Vagas: 20, Reservadas: 11, Preco: 60, DuracaoH: 2, MesesAlta: []int{12, 1, 2}},
			{Nome: "Passeio a Cavalo no Pasto", Vagas: 6, Reservadas: 4, Preco: 120, DuracaoH: 3, MesesAlta: []int{7, 12}},
		},
		Hospedagem: []Hospedagem{
			{Nome: "Chalé da Figueira", Tipo: "chalé", Capacidade: 4, PrecoNoite: 280, NoitesDisponiveis: 30, NoitesOcupadas: 18},
			{Nome: "Casa da Sede", Tipo: "casa", Capacidade: 6, PrecoNoite: 350, NoitesDisponiveis: 30, NoitesOcupadas: 21},
			{Nome: "Quarto do Celeiro", Tipo: "quarto", Capacidade: 2, PrecoNoite: 160, NoitesDisponiveis: 30, NoitesOcupadas: 9},
		},
		Reservas: []Reserva{
			{Experiencia: "Trilha do Cafezal", Data: "2026-12-18", Pessoas: 4},
			{Experiencia: "Colheita na Horta", Data: "2026-12-20", Pessoas: 6},
			{Experiencia: "Passeio a Cavalo no Pasto", Data: "2026-12-27", Pessoas: 2},
			{Experiencia: "Ordenha e Queijo Fresco", Data: "2026-12-10", Pessoas: 8},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(FazendaDemo(), DataDemo)
	s := "ARA 585 — Turismo Rural (demo local, dados fictícios)\n"
	s += fmt.Sprintf("%s · referência %s (mês %d)\n", r.Fazenda, DataDemo, r.MesReferencia)
	s += "Roteiros e vagas:\n"
	for _, rot := range r.Roteiros {
		lotado := ""
		if rot.Lotado {
			lotado = " · LOTADO"
		}
		alta := ""
		if rot.EmAltaNoMes {
			alta = " · em alta neste mês"
		}
		s += fmt.Sprintf("  %-26s %d/%d vagas · ocupação %.1f%% · restam %d · %s%s%s\n",
			rot.Nome, rot.Reservadas, rot.Vagas, rot.Ocupacao, rot.VagasRestantes, BRL(rot.Receita), lotado, alta)
	}
	s += fmt.Sprintf("Ocupação dos roteiros: %.1f%% (%d/%d) · receita %s de %s possíveis\n",
		r.OcupacaoRoteiros, r.ReservadasTotal, r.VagasTotal, BRL(r.ReceitaRoteiros), BRL(r.PotencialRoteiros))
	s += "Hospedagem simples:\n"
	for _, h := range r.Hospedagem {
		s += fmt.Sprintf("  %-18s %s p/ %d · %d/%d noites · ocupação %.1f%% · %s\n",
			h.Nome, h.Tipo, h.Capacidade, h.NoitesOcupadas, h.NoitesDisponiveis, h.Ocupacao, BRL(h.Receita))
	}
	s += fmt.Sprintf("Ocupação da hospedagem: %.1f%% · receita %s\n", r.OcupacaoHospedagem, BRL(r.ReceitaHospedagem))
	if r.ProximaReserva != nil {
		s += fmt.Sprintf("Próxima reserva: %s em %s (%d pessoas), daqui a %d dias · %d reservas futuras (%d pessoas)\n",
			r.ProximaReserva.Experiencia, r.ProximaReserva.Data, r.ProximaReserva.Pessoas,
			r.ProximaReserva.DiasAte, r.ReservasFuturas, r.PessoasFuturas)
	}
	s += "Ressalva: " + Ressalva + "\n"
	return s
}
