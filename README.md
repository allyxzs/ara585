# ARA 585 — Turismo Rural

![Demonstração do ARA 585](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 585: placa de madeira de fazenda com trilha tracejada">

**A placa de madeira da fazenda, só que local: roteiros e vagas, reservas de experiências, hospedagem simples e a sazonalidade que você registrou — sem plataforma, sem comissão e sem nuvem.**

Família ARA 5xx (Agentes de Domínio). Local e privado: roda em `127.0.0.1:5850`, só com a biblioteca padrão do Go, sem dependências, sem CDN e sem mandar dado algum para fora da máquina. Não há integração com site de reservas nem cobrança de hóspede — os preços, vagas e meses de alta são os que você coloca no arquivo JSON.

## O que faz

- **Roteiros e vagas** — cada roteiro traz vagas, reservadas, preço por pessoa e duração; o agente mostra ocupação, vagas restantes, lotados e receita × receita potencial se lotasse.
- **Sazonalidade registrada** — cada roteiro guarda seus meses de alta (1–12); a partir da data de referência, o agente aponta quais roteiros estão em alta neste mês.
- **Reservas de experiências** — lista de reservas com data e pessoas; o agente encontra a próxima, quantas são futuras e quantas pessoas vêm.
- **Hospedagem simples** — chalé, casa e quarto com capacidade, preço da noite e noites disponíveis/ocupadas do mês: ocupação e receita de cada um e do conjunto, mais a estimativa de uma estadia (noites × preço + limpeza, dividido por hóspede).
- **Interface web** em forma de placa de madeira de fazenda: tábuas com pregos, letreiro entalhado pendurado por correntes, mapa de trilha pintado com paradas clicáveis e plaquinhas de roteiro pregadas.
- **Gráfico SVG** gerado pelo próprio código (comando `grafico`), determinístico byte a byte.

## Exemplo conferido (demo)

`./bin/ara585 demo` usa dados fictícios fixos (referência 2026-12-15) e imprime, entre outras linhas:

```text
  Trilha do Cafezal          9/12 vagas · ocupação 75.0% · restam 3 · R$ 720,00
  Ordenha e Queijo Fresco    8/8 vagas · ocupação 100.0% · restam 0 · R$ 360,00 · LOTADO · em alta neste mês
Ocupação dos roteiros: 69.6% (32/46) · receita R$ 2.220,00 de R$ 3.240,00 possíveis
Ocupação da hospedagem: 53.3% · receita R$ 13.830,00
Próxima reserva: Trilha do Cafezal em 2026-12-18 (4 pessoas), daqui a 3 dias
```

![Placa da fazenda do ARA 585](assets/print.png)

![Gráfico gerado pelo próprio ARA 585](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão).

```bash
./bin/ara585 demo                              # demonstração determinística offline
./bin/ara585 analisar exemplo/fazenda.json     # resume a fazenda JSON
./bin/ara585 analisar minha.json 2026-12-15    # com data de referência
./bin/ara585 estimativa 280 3 4 60             # 3 noites, 4 hóspedes, limpeza R$ 60
./bin/ara585 grafico assets/grafico.svg        # regenera o gráfico
./bin/ara585 serve                             # http://127.0.0.1:5850
./bin/ara585 --version
```

O formato do arquivo está em [`exemplo/fazenda.json`](exemplo/fazenda.json): `fazenda`, `roteiros[]` (`nome`, `vagas`, `reservadas`, `preco`, `duracaoH`, `mesesAlta`), `hospedagem[]` (`nome`, `tipo`, `capacidade`, `precoNoite`, `noitesDisponiveis`, `noitesOcupadas`) e `reservas[]` (`experiencia`, `data`, `pessoas`). Reservadas acima das vagas ou mês de alta inválido são erros claros, não números inventados.

## Interface web e API JSON

`./bin/ara585 serve` sobe só em localhost (`127.0.0.1:5850`):

| Rota | O que devolve |
|---|---|
| `GET /` | placa de madeira com mapa de trilha e plaquinhas |
| `GET /api/health` | `{"ok":true,"agente":"ara585","porta":5850}` |
| `GET /api/demo` | fazenda da demo + resumo JSON |
| `POST /api/analisar` | `{"fazenda": {...}, "referencia": "2026-12-15"}` → resumo |
| `POST /api/estimativa` | `{"precoNoite":280,"noites":3,"hospedes":4,"taxaLimpeza":60}` → total e por pessoa |

## Testes

```bash
make test    # go vet + go test ./... -count=1
make check   # testes + gráfico com diff byte a byte + demo
make assets  # regenera print.png e demo.gif (Python + PIL)
```

Os testes cobrem a análise da demo conferida (ocupações, lotado, alta do mês, receitas, próxima reserva), erros de registro, estimativa de estadia, demo e gráfico determinísticos e o servidor (`/api/health`, `/api/demo`, `/api/analisar`, `/api/estimativa`, página). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, gráfico com diff e os comandos `analisar`/`estimativa`.

## Privacidade

Tudo local: reservas e preços da fazenda não saem da máquina; não há conta, telemetria nem rede externa. O servidor escuta apenas em `127.0.0.1`.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
