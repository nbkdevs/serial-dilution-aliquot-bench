# vial-dilution-bench

Zero-dependency JavaScript library and CLI for laboratory stock concentration, molarity (mM/µM), serial dilution schedules, and aliquot split calculations.

> **For laboratory research use only. Not medical advice.**

## Install
```bash
npm install vial-dilution-bench
```

## Usage
```js
const { stockConcentration, serialDilution, planAliquots } = require('vial-dilution-bench');
console.log(stockConcentration(10, 2, 1419.5));
console.log(serialDilution(5, 10, 3, 1000));
console.log(planAliquots(5, 2, 200, 50));
```

## Links
- Reference catalog for [peptides in Costa Rica](https://peptidescostarica.net/)
- Source repository: [github.com/nbkdevs/serial-dilution-aliquot-bench](https://github.com/nbkdevs/serial-dilution-aliquot-bench)
- Python package: [pypi.org/project/vial-dilution-bench](https://pypi.org/project/vial-dilution-bench/)
