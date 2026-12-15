// ARA 585 — Turismo Rural: roteiros, hospedagem e experiências da fazenda.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 585 — Turismo Rural (local e privado)
Uso:
  ara585 demo                     demonstração determinística offline
  ara585 analisar arquivo.json [AAAA-MM-DD]
                                  resume a fazenda JSON (exemplo/fazenda.json)
  ara585 estimativa <preçoNoite> <noites> <hóspedes> [taxaLimpeza]
                                  total da hospedagem e valor por pessoa
  ara585 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara585 serve                    placa da fazenda em http://127.0.0.1:5850
  ara585 --version | --help
Ressalva: organização da fazenda apenas; não é plataforma de reservas.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara585", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "estimativa":
		if len(args) < 4 {
			falhar(fmt.Errorf("uso: ara585 estimativa <preçoNoite> <noites> <hóspedes> [taxaLimpeza]"))
		}
		preco, err1 := strconv.ParseFloat(args[1], 64)
		noites, err2 := strconv.Atoi(args[2])
		hospedes, err3 := strconv.Atoi(args[3])
		limpeza := 0.0
		var err4 error
		if len(args) > 4 {
			limpeza, err4 = strconv.ParseFloat(args[4], 64)
		}
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			falhar(fmt.Errorf("preço, noites, hóspedes e limpeza precisam ser números (ex.: 280 3 4 60)"))
		}
		total, porPessoa, err := EstimativaHospedagem(preco, noites, hospedes, limpeza)
		if err != nil {
			falhar(err)
		}
		fmt.Printf("Hospedagem: %d noites a %s + limpeza %s = %s · %s por pessoa (%d hóspedes)\n",
			noites, BRL(preco), BRL(limpeza), BRL(total), BRL(porPessoa), hospedes)
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara585 analisar arquivo.json [AAAA-MM-DD]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		f, err := LerFazenda(dados)
		if err != nil {
			falhar(err)
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Analisar(f, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 585 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
