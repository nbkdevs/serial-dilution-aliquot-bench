'use strict';
// For laboratory research use only. Not medical advice.

function round4(n) { return Math.round(n * 10000) / 10000; }

function stockConcentration(vialMassMg, solventVolumeMl, molecularWeightDa = 0) {
  if (!(vialMassMg > 0) || !(solventVolumeMl > 0)) throw new Error('vialMassMg and solventVolumeMl must be positive numbers');
  if (molecularWeightDa < 0) throw new Error('molecularWeightDa cannot be negative');
  const mgPerMl = vialMassMg / solventVolumeMl;
  const ugPerMl = mgPerMl * 1000;
  const millimolar = molecularWeightDa > 0 ? (mgPerMl / molecularWeightDa) * 1000 : 0;
  return {
    vialMassMg: round4(vialMassMg),
    solventVolumeMl: round4(solventVolumeMl),
    mgPerMl: round4(mgPerMl),
    ugPerMl: round4(ugPerMl),
    millimolar: round4(millimolar),
    micromolar: round4(millimolar * 1000),
  };
}

function requiredSolventMl(vialMassMg, targetMgPerMl) {
  if (!(vialMassMg > 0) || !(targetMgPerMl > 0)) throw new Error('vialMassMg and targetMgPerMl must be positive numbers');
  return round4(vialMassMg / targetMgPerMl);
}

function serialDilution(stockMgPerMl, factor, steps, finalTubeVolumeUl = 1000) {
  if (!(stockMgPerMl > 0) || !(factor > 1) || !(steps >= 1) || !(finalTubeVolumeUl > 0)) throw new Error('Invalid serial dilution parameters');
  const transferUl = finalTubeVolumeUl / factor;
  const diluentUl = finalTubeVolumeUl - transferUl;
  const rows = [];
  let cur = stockMgPerMl, cum = 1;
  for (let i = 1; i <= steps; i++) {
    cur /= factor; cum *= factor;
    rows.push({ step: i, cumulativeFactor: round4(cum), concentrationMgPerMl: round4(cur), transferUl: round4(transferUl), diluentUl: round4(diluentUl) });
  }
  return rows;
}

function planAliquots(stockMgPerMl, totalVolumeMl, aliquotVolumeUl, deadVolumeUl = 50) {
  if (!(stockMgPerMl > 0) || !(totalVolumeMl > 0) || !(aliquotVolumeUl > 0) || deadVolumeUl < 0) throw new Error('Invalid aliquot parameters');
  const usableUl = totalVolumeMl * 1000 - deadVolumeUl;
  if (usableUl <= 0) throw new Error('Usable volume must exceed dead volume');
  const count = Math.floor(usableUl / aliquotVolumeUl);
  return {
    count,
    volumePerAliquotUl: round4(aliquotVolumeUl),
    massPerAliquotUg: round4(stockMgPerMl * aliquotVolumeUl),
    residualVolumeUl: round4(totalVolumeMl * 1000 - count * aliquotVolumeUl),
  };
}

module.exports = { stockConcentration, requiredSolventMl, serialDilution, planAliquots };
