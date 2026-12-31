#!/usr/bin/env node
'use strict';
const { stockConcentration, serialDilution, planAliquots } = require('./index');
const args = process.argv.slice(2);
const cmd = args[0] || 'stock';
if (cmd === 'stock') console.log(JSON.stringify(stockConcentration(Number(args[1] || 10), Number(args[2] || 2), Number(args[3] || 0)), null, 2));
else if (cmd === 'serial') console.log(JSON.stringify(serialDilution(Number(args[1] || 5), Number(args[2] || 10), Number(args[3] || 3), Number(args[4] || 1000)), null, 2));
else if (cmd === 'aliquots') console.log(JSON.stringify(planAliquots(Number(args[1] || 5), Number(args[2] || 2), Number(args[3] || 200), Number(args[4] || 50)), null, 2));
else { console.error('Usage: vial-dilution-bench [stock|serial|aliquots] ...'); process.exit(1); }
