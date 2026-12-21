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

## Copyright notices

The MIT terms in LICENSE (also displayed in About) apply to:

- Wails v2 — Copyright (c) 2018-Present Lea Anthony
- React and React DOM — Copyright (c) Meta Platforms, Inc. and affiliates.

### Go standard library, golang.org/x/mod and golang.org/x/sys (BSD-3-Clause)

Copyright 2009 The Go Authors.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google LLC nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
