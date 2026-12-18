# ARA 2084 — Laboratorio de Escenarios de Geoingeniería

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Un laboratorio del velo estratosférico: poder de enfriamiento, choque de terminación y gobernanza para escenarios de geoingeniería solar.

## Qué hace

Explora escenarios de geoingeniería solar (inyección de aerosoles estratosféricos, aclaramiento de nubes marinas, adelgazamiento de cirros, escudos espaciales) con un modelo de juguete transparente: enfriamiento = 0,75 K por W/m² de forzamiento, y nota de riesgo a partir de método, forzamiento, duración, trayectoria de gases de efecto invernadero, gobernanza (tratado / unilateral / ninguna) y monitoreo. Señala choque de terminación, riesgos para ozono y lluvias, brechas de gobernanza y enmascaramiento de emisiones, con salvaguardas (exige un tratado, financia el monitoreo, combina con recortes, planifica una salida).

Panel oscuro premium bajo un velo estratosférico (neón amarillo/cian): la opacidad del velo sigue el mayor enfriamiento, y las tarjetas llevan barras de riesgo y chips de salvaguarda.

## Demo (salida real, datos ficticios fijos, 2026-12-18)

```text
ARA 2084 — Geoengineering Scenarios Lab (demo, 2026-12-18)
- SAI unilateral, big and fast            97.4 severe    sai · cooling 1.50 K · 40 years · GHG high · unilateral · monitoring 3/10 -> [termination_shock plan_exit ozone_risk rainfall_shift governance_gap require_treaty masking_emissions pair_with_cuts weak_monitoring fund_monitoring long_commitment]
- Space shades, century scale             72.0 high      shades · cooling 1.12 K · 80 years · GHG high · none · monitoring 5/10 -> [termination_shock plan_exit governance_gap require_treaty masking_emissions pair_with_cuts long_commitment]
- SAI treaty, modest and watched          40.8 moderate  sai · cooling 0.60 K · 25 years · GHG medium · treaty · monitoring 9/10 -> [ozone_risk]
- Marine cloud brightening, regional      25.8 low       mcb · cooling 0.45 K · 15 years · GHG medium · treaty · monitoring 7/10 -> []
- Cirrus thinning pilot                   12.2 low       cirrus · cooling 0.30 K · 10 years · GHG low · treaty · monitoring 8/10 -> []
5 scenarios · mean risk 49.6 · 1 severe · max cooling 1.50 K
```

![Captura](assets/print.png)

## Gráfico (generado por el propio código)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

Cero dependencias, solo biblioteca estándar. El servidor escucha **solo en 127.0.0.1**: nada sale de tu máquina, sin CDN, sin telemetría. (Go)

```sh
./bin/ara2084 demo
./bin/ara2084 scenario exemplo/scenarios.json
./bin/ara2084 grafico assets/grafico.svg
./bin/ara2084 serve        # http://127.0.0.1:20840
./bin/ara2084 --version
./bin/ara2084 demo --lang es
make check
```

The web UI is fully trilingual (EN default, PT, ES) with a visible selector and the preference saved in `localStorage`.

## API (solo local)

- `GET /api/health` → `{"ok":true,"agente":"ara2084","porta":20840}`
- `GET /api/demo` → demo summary JSON
- `POST /api/scenario` with `{"scenarios":[...]}` (see `exemplo/scenarios.json`) → summary JSON

## Pruebas

`make check` ejecuta la suite completa (incluidas comprobaciones trilingües de UI/READMEs), regenera el gráfico y verifica el diff byte a byte, y ejecuta la demo y el comando principal en el ejemplo.

## Privacidad

Local-first: tus entradas se procesan en esta máquina y nunca se envían a ninguna parte. Sin cuentas, sin rastreo.

## Límites honestos

Límites honestos: modelo educativo simplificado con coeficientes inventados, no es un modelo climático ni recomendación de política pública. Los efectos reales de la geoingeniería solar son regionales, inciertos y controvertidos; reducir emisiones sigue siendo la única palanca probada. Para decisiones, sigue evaluaciones del IPCC y de academias nacionales.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
