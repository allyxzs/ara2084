# ARA 2084 — Laboratório de Cenários de Geoengenharia

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Um laboratório do véu estratosférico: poder de resfriamento, choque de término e governança para cenários de geoengenharia solar.

## O que faz

Explora cenários de geoengenharia solar (injeção de aerossóis estratosféricos, clareamento de nuvens marinhas, afinamento de cirros, escudos espaciais) com um modelo de brinquedo transparente: resfriamento = 0,75 K por W/m² de forçamento, e nota de risco a partir de método, forçamento, duração, trajetória de gases de efeito estufa, governança (tratado / unilateral / nenhuma) e monitoramento. Sinaliza choque de término, riscos a ozônio e chuvas, lacunas de governança e mascaramento de emissões, com salvaguardas (exija um tratado, financie monitoramento, combine com cortes, planeje uma saída).

Dashboard escuro premium sob um véu estratosférico (neon amarelo/ciano): a opacidade do véu segue o maior resfriamento, e os cartões trazem barras de risco e chips de salvaguarda.

## Demo (saída real, dados fictícios fixos, 2026-12-18)

```text
ARA 2084 — Geoengineering Scenarios Lab (demo, 2026-12-18)
- SAI unilateral, big and fast            97.4 severe    sai · cooling 1.50 K · 40 years · GHG high · unilateral · monitoring 3/10 -> [termination_shock plan_exit ozone_risk rainfall_shift governance_gap require_treaty masking_emissions pair_with_cuts weak_monitoring fund_monitoring long_commitment]
- Space shades, century scale             72.0 high      shades · cooling 1.12 K · 80 years · GHG high · none · monitoring 5/10 -> [termination_shock plan_exit governance_gap require_treaty masking_emissions pair_with_cuts long_commitment]
- SAI treaty, modest and watched          40.8 moderate  sai · cooling 0.60 K · 25 years · GHG medium · treaty · monitoring 9/10 -> [ozone_risk]
- Marine cloud brightening, regional      25.8 low       mcb · cooling 0.45 K · 15 years · GHG medium · treaty · monitoring 7/10 -> []
- Cirrus thinning pilot                   12.2 low       cirrus · cooling 0.30 K · 10 years · GHG low · treaty · monitoring 8/10 -> []
5 scenarios · mean risk 49.6 · 1 severe · max cooling 1.50 K
```

![Print](assets/print.png)

## Gráfico (gerado pelo próprio código)

![grafico](assets/grafico.svg)

## Como rodar

Zero dependências, só biblioteca padrão. O servidor escuta **só em 127.0.0.1** — nada sai da sua máquina, sem CDN, sem telemetria. (Go)

```sh
./bin/ara2084 demo
./bin/ara2084 scenario exemplo/scenarios.json
./bin/ara2084 grafico assets/grafico.svg
./bin/ara2084 serve        # http://127.0.0.1:20840
./bin/ara2084 --version
./bin/ara2084 demo --lang pt
make check
```

The web UI is fully trilingual (EN default, PT, ES) with a visible selector and the preference saved in `localStorage`.

## API (só local)

- `GET /api/health` → `{"ok":true,"agente":"ara2084","porta":20840}`
- `GET /api/demo` → demo summary JSON
- `POST /api/scenario` with `{"scenarios":[...]}` (see `exemplo/scenarios.json`) → summary JSON

## Testes

`make check` roda a suíte completa (incluindo checagens trilíngues de UI/READMEs), regenera o gráfico e confere o diff byte a byte, e roda a demo e o comando principal no exemplo.

## Privacidade

Local-first: suas entradas são processadas nesta máquina e nunca enviadas a lugar nenhum. Sem contas, sem rastreamento.

## Limites honestos

Limites honestos: modelo educacional simplificado com coeficientes inventados, não é um modelo climático nem recomendação de política pública. Efeitos reais da geoengenharia solar são regionais, incertos e contestados; cortar emissões continua sendo a única alavanca comprovada. Para decisões, siga avaliações do IPCC e de academias nacionais.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
