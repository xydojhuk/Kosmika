# Third-party notices

Kosmika's own source code is licensed under the [MIT License](LICENSE).
The repository also bundles third-party data and depends on third-party libraries, which are governed by their own terms.

Terms of the bundled data and dependencies are listed below.

## Bundled data

| Data | Location | Source | Terms |
| --- | --- | --- | --- |
| **VSOP87C** planetary theory | `astro/ephemeris/data/vsop87c/` | P. Bretagnon, G. Francou — *Astron. Astrophys.* 202, 309 (1988); distributed by [IMCCE](https://ftp.imcce.fr/pub/ephem/planets/vsop87/) / [CDS VizieR VI/81](https://cdsarc.cds.unistra.fr/viz-bin/cat/VI/81) | Scientific data, freely distributed by the authors' institutions |
| **IAU 2000/2006 nutation series** (`tab5.3a`, `tab5.3b`) | `astro/ephemeris/data/nutation/` | [IERS Conventions (2010)](https://iers-conventions.obspm.fr/conventions_material.php), chapter 5 | Published by the IERS |
| **Earth Orientation Parameters** (`finals2000A.all`) | `assets/finals2000A.all` | [IERS Rapid Service / Prediction Center](https://datacenter.iers.org/) | Published by the IERS |

## Algorithms and references

The following are implemented from published formulas; no third-party source code is copied:

- Jean Meeus, *Astronomical Algorithms*, 2nd ed., Willmann-Bell (1998) — lunar theory (tables 47.A / 47.B) and auxiliary formulas
- E. M. Standish, [*Keplerian Elements for Approximate Positions of the Major Planets*](https://ssd.jpl.nasa.gov/planets/approx_pos.html), JPL
- IERS Conventions (2010), G. Petit & B. Luzum (eds.), IERS Technical Note 36

## Software dependencies

| Component | License |
| --- | --- |
| [Wails v2](https://github.com/wailsapp/wails) | MIT |
| [React](https://github.com/facebook/react), [React DOM](https://github.com/facebook/react) | MIT |
| [Vite](https://github.com/vitejs/vite), [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react) | MIT |
| [TypeScript](https://github.com/microsoft/TypeScript) | Apache-2.0 |
| Go standard library | BSD-3-Clause |
