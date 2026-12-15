// ARA 585 — Turismo Rural. Núcleo local e determinístico: roteiros e
// vagas, reservas de experiências, hospedagem simples e sazonalidade
// registrada pela própria fazenda. Não vende pacote, não busca preço de
// concorrente e não promete ocupação — só organiza os números informados.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type Roteiro struct {
	Nome       string  `json:"nome"`
	Vagas      int     `json:"vagas"`
	Reservadas int     `json:"reservadas"`
	Preco      float64 `json:"preco"` // por pessoa, informado pela fazenda
	DuracaoH   float64 `json:"duracaoH"`
	MesesAlta  []int   `json:"mesesAlta"` // sazonalidade registrada (1-12)
}

type Hospedagem struct {
	Nome              string  `json:"nome"`
	Tipo              string  `json:"tipo"`
	Capacidade        int     `json:"capacidade"`
	PrecoNoite        float64 `json:"precoNoite"`
	NoitesDisponiveis int     `json:"noitesDisponiveis"`
	NoitesOcupadas    int     `json:"noitesOcupadas"`
}

type Reserva struct {
	Experiencia string `json:"experiencia"`
	Data        string `json:"data"`
	Pessoas     int    `json:"pessoas"`
}

type Fazenda struct {
	Nome       string       `json:"fazenda"`
	Roteiros   []Roteiro    `json:"roteiros"`
	Hospedagem []Hospedagem `json:"hospedagem"`
	Reservas   []Reserva    `json:"reservas"`
}

type RoteiroResumo struct {
	Roteiro
	VagasRestantes   int     `json:"vagasRestantes"`
	Ocupacao         float64 `json:"ocupacao"` // percentual 0..100
	Lotado           bool    `json:"lotado"`
	Receita          float64 `json:"receita"`          // reservadas × preço
	ReceitaPotencial float64 `json:"receitaPotencial"` // vagas × preço
	EmAltaNoMes      bool    `json:"emAltaNoMes"`
}

type HospedagemResumo struct {
	Hospedagem
	Ocupacao float64 `json:"ocupacao"`
	Receita  float64 `json:"receita"` // noites ocupadas × preço da noite
}

type ReservaResumo struct {
	Reserva
	DiasAte int `json:"diasAte"`
}

type Resumo struct {
	Fazenda            string             `json:"fazenda"`
	Referencia         string             `json:"referencia"`
	MesReferencia      int                `json:"mesReferencia"`
	Roteiros           []RoteiroResumo    `json:"roteiros"`
	VagasTotal         int                `json:"vagasTotal"`
	ReservadasTotal    int                `json:"reservadasTotal"`
	OcupacaoRoteiros   float64            `json:"ocupacaoRoteiros"`
	RoteirosLotados    int                `json:"roteirosLotados"`
	ReceitaRoteiros    float64            `json:"receitaRoteiros"`
	PotencialRoteiros  float64            `json:"potencialRoteiros"`
	EmAltaNoMes        []string           `json:"emAltaNoMes"`
	Hospedagem         []HospedagemResumo `json:"hospedagem"`
	OcupacaoHospedagem float64            `json:"ocupacaoHospedagem"`
	ReceitaHospedagem  float64            `json:"receitaHospedagem"`
	ProximaReserva     *ReservaResumo     `json:"proximaReserva,omitempty"`
	ReservasFuturas    int                `json:"reservasFuturas"`
	PessoasFuturas     int                `json:"pessoasFuturas"`
	Ressalva           string             `json:"ressalva"`
}

const Ressalva = "Organização da fazenda apenas: preços, vagas e meses de alta são os que você registrou. Não é plataforma de reservas, não cobra hóspede e não promete ocupação."

func percentual(parte, total float64) float64 {
	if total <= 0 {
		return 0
	}
	return round1(parte / total * 100)
}

// EstimativaHospedagem soma noites × preço + taxa de limpeza única,
// dividindo pelo número de hóspedes. Conta simples, sem taxa de plataforma.
func EstimativaHospedagem(precoNoite float64, noites, hospedes int, taxaLimpeza float64) (total, porPessoa float64, err error) {
	if precoNoite < 0 || taxaLimpeza < 0 {
		return 0, 0, fmt.Errorf("preço da noite e taxa de limpeza não podem ser negativos")
	}
	if noites <= 0 || hospedes <= 0 {
		return 0, 0, fmt.Errorf("noites e hóspedes precisam ser positivos")
	}
	total = round2(precoNoite*float64(noites) + taxaLimpeza)
	return total, round2(total / float64(hospedes)), nil
}

// Analisar resume a fazenda em relação à data de referência (AAAA-MM-DD):
// ocupação e receita dos roteiros, quem está em alta no mês, ocupação da
// hospedagem e a próxima reserva de experiência.
func Analisar(f Fazenda, referencia string) (Resumo, error) {
	ref, err := time.Parse("2006-01-02", referencia)
	if err != nil {
		return Resumo{}, fmt.Errorf("data de referência inválida %q (use AAAA-MM-DD)", referencia)
	}
	mes := int(ref.Month())
	r := Resumo{Fazenda: f.Nome, Referencia: referencia, MesReferencia: mes, Ressalva: Ressalva}
	for _, rot := range f.Roteiros {
		if rot.Vagas < 0 || rot.Reservadas < 0 || rot.Preco < 0 {
			return Resumo{}, fmt.Errorf("roteiro %q com número negativo", rot.Nome)
		}
		if rot.Reservadas > rot.Vagas {
			return Resumo{}, fmt.Errorf("roteiro %q: reservadas (%d) acima das vagas (%d)", rot.Nome, rot.Reservadas, rot.Vagas)
		}
		emAlta := false
		for _, m := range rot.MesesAlta {
			if m < 1 || m > 12 {
				return Resumo{}, fmt.Errorf("roteiro %q: mês de alta inválido %d", rot.Nome, m)
			}
			if m == mes {
				emAlta = true
			}
		}
		rr := RoteiroResumo{
			Roteiro:          rot,
			VagasRestantes:   rot.Vagas - rot.Reservadas,
			Ocupacao:         percentual(float64(rot.Reservadas), float64(rot.Vagas)),
			Lotado:           rot.Vagas > 0 && rot.Reservadas == rot.Vagas,
			Receita:          round2(float64(rot.Reservadas) * rot.Preco),
			ReceitaPotencial: round2(float64(rot.Vagas) * rot.Preco),
			EmAltaNoMes:      emAlta,
		}
		if rr.Lotado {
			r.RoteirosLotados++
		}
		if emAlta {
			r.EmAltaNoMes = append(r.EmAltaNoMes, rot.Nome)
		}
		r.VagasTotal += rot.Vagas
		r.ReservadasTotal += rot.Reservadas
		r.ReceitaRoteiros += rr.Receita
		r.PotencialRoteiros += rr.ReceitaPotencial
		r.Roteiros = append(r.Roteiros, rr)
	}
	r.OcupacaoRoteiros = percentual(float64(r.ReservadasTotal), float64(r.VagasTotal))
	r.ReceitaRoteiros = round2(r.ReceitaRoteiros)
	r.PotencialRoteiros = round2(r.PotencialRoteiros)
	if r.EmAltaNoMes == nil {
		r.EmAltaNoMes = []string{}
	}
	noitesDisp, noitesOcup := 0, 0
	for _, h := range f.Hospedagem {
		if h.NoitesDisponiveis < 0 || h.NoitesOcupadas < 0 || h.PrecoNoite < 0 {
			return Resumo{}, fmt.Errorf("hospedagem %q com número negativo", h.Nome)
		}
		if h.NoitesOcupadas > h.NoitesDisponiveis {
			return Resumo{}, fmt.Errorf("hospedagem %q: noites ocupadas acima das disponíveis", h.Nome)
		}
		hr := HospedagemResumo{
			Hospedagem: h,
			Ocupacao:   percentual(float64(h.NoitesOcupadas), float64(h.NoitesDisponiveis)),
			Receita:    round2(float64(h.NoitesOcupadas) * h.PrecoNoite),
		}
		noitesDisp += h.NoitesDisponiveis
		noitesOcup += h.NoitesOcupadas
		r.ReceitaHospedagem += hr.Receita
		r.Hospedagem = append(r.Hospedagem, hr)
	}
	r.OcupacaoHospedagem = percentual(float64(noitesOcup), float64(noitesDisp))
	r.ReceitaHospedagem = round2(r.ReceitaHospedagem)
	reservas := append([]Reserva(nil), f.Reservas...)
	sort.Slice(reservas, func(i, j int) bool { return reservas[i].Data < reservas[j].Data })
	for _, res := range reservas {
		d, err := time.Parse("2006-01-02", res.Data)
		if err != nil {
			return Resumo{}, fmt.Errorf("data de reserva inválida %q", res.Data)
		}
		dias := int(d.Sub(ref).Hours() / 24)
		if dias >= 0 {
			r.ReservasFuturas++
			r.PessoasFuturas += res.Pessoas
			if r.ProximaReserva == nil {
				r.ProximaReserva = &ReservaResumo{Reserva: res, DiasAte: dias}
			}
		}
	}
	return r, nil
}

func LerFazenda(dados []byte) (Fazenda, error) {
	var f Fazenda
	if err := json.Unmarshal(dados, &f); err != nil {
		return f, fmt.Errorf("JSON inválido: %w", err)
	}
	return f, nil
}

func BRL(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	partes := strings.Split(s, ".")
	inteiro := partes[0]
	sinal := ""
	if strings.HasPrefix(inteiro, "-") {
		sinal, inteiro = "-", inteiro[1:]
	}
	var grupos []string
	for len(inteiro) > 3 {
		grupos = append([]string{inteiro[len(inteiro)-3:]}, grupos...)
		inteiro = inteiro[:len(inteiro)-3]
	}
	grupos = append([]string{inteiro}, grupos...)
	return "R$ " + sinal + strings.Join(grupos, ".") + "," + partes[1]
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
