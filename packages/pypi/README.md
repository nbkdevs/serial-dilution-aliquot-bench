# vial-dilution-bench

Pure-Python laboratory utility for computing reconstituted stock concentration (mg/mL and µg/mL), molarity (mM/µM) from molecular weight, serial dilution steps, and aliquot splits.

> **For laboratory research use only. Not medical advice.**

## Install
```bash
pip install vial-dilution-bench
```

## Usage
```python
from vial_dilution_bench import stock_concentration, serial_dilution, plan_aliquots
print(stock_concentration(10.0, 2.0, 1419.5))
```

## Links
- Reference catalog for [peptides in Costa Rica](https://peptidescostarica.net/)
- Source repository: [github.com/nbkdevs/serial-dilution-aliquot-bench](https://github.com/nbkdevs/serial-dilution-aliquot-bench)
- Node.js package: [npmjs.com/package/vial-dilution-bench](https://www.npmjs.com/package/vial-dilution-bench)
