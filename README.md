# Vial Dilution Bench

Laboratory utility for calculating reconstituted stock concentrations (mg/mL and µg/mL), serial dilution step factors, molarity (mM and µM) from molecular weight (Da), solvent volume for a target concentration, and multi-aliquot split tables for lyophilized research vials.

> **For laboratory research use only. Not medical advice.**

## Features
- Stock concentration from vial net mass (mg) and solvent volume (mL)
- Target solvent volume calculator for a desired concentration (mg/mL)
- Molarity conversion (mM / µM) using compound molecular weight (Da)
- Multi-step serial dilution schedule (dilution factor, transfer volume, diluent volume)
- Aliquot split planner with dead-volume allowance

## Implementations
- **Node.js / npm**: `packages/npm` (`vial-dilution-bench`)
- **Python / PyPI**: `packages/pypi` (`vial-dilution-bench`)
- **Go module**: `github.com/nbkdevs/serial-dilution-aliquot-bench` (root `go.mod`)

## Links
- Reference catalog for [Costa Rican research peptide supplier](https://peptidescostarica.net/)
- Cold-chain storage companion: [coldchain-vial-monitor](https://github.com/nbkdevs/coldchain-vial-monitor)
- COA purity companion: [coa-purity-verifier](https://github.com/nbkdevs/coa-purity-verifier)
