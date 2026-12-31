// Package vialdilutionbench computes laboratory stock concentrations, molarity,
// serial dilutions, and aliquot split volumes for lyophilized research vials.
//
// For laboratory research use only. Not medical advice.
package vialdilutionbench

import (
	"errors"
	"math"
)

// StockResult holds calculated concentration values for a reconstituted vial.
type StockResult struct {
	VialMassMg      float64
	SolventVolumeMl float64
	MgPerMl         float64
	UgPerMl         float64
	Millimolar      float64
	Micromolar      float64
}

// DilutionStep represents one tube in a serial dilution series.
type DilutionStep struct {
	Step             int
	CumulativeFactor float64
	ConcentrationMg  float64
	TransferUl       float64
	DiluentUl        float64
}

// AliquotPlan summarizes splitting a stock solution into microtubes.
type AliquotPlan struct {
	Count              int
	VolumePerAliquotUl float64
	MassPerAliquotUg   float64
	ResidualVolumeUl   float64
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

// StockConcentration computes mg/mL, ug/mL, mM, and uM.
func StockConcentration(vialMassMg, solventVolumeMl, molecularWeightDa float64) (StockResult, error) {
	if vialMassMg <= 0 || solventVolumeMl <= 0 {
		return StockResult{}, errors.New("vialMassMg and solventVolumeMl must be positive")
	}
	if molecularWeightDa < 0 {
		return StockResult{}, errors.New("molecularWeightDa cannot be negative")
	}
	mgPerMl := vialMassMg / solventVolumeMl
	ugPerMl := mgPerMl * 1000.0
	mm := 0.0
	um := 0.0
	if molecularWeightDa > 0 {
		mm = (mgPerMl / molecularWeightDa) * 1000.0
		um = mm * 1000.0
	}
	return StockResult{
		VialMassMg:      round4(vialMassMg),
		SolventVolumeMl: round4(solventVolumeMl),
		MgPerMl:         round4(mgPerMl),
		UgPerMl:         round4(ugPerMl),
		Millimolar:      round4(mm),
		Micromolar:      round4(um),
	}, nil
}

// RequiredSolventMl returns solvent volume (mL) needed to reach targetMgPerMl.
func RequiredSolventMl(vialMassMg, targetMgPerMl float64) (float64, error) {
	if vialMassMg <= 0 || targetMgPerMl <= 0 {
		return 0, errors.New("vialMassMg and targetMgPerMl must be positive")
	}
	return round4(vialMassMg / targetMgPerMl), nil
}

// SerialDilution generates a multi-step serial dilution table.
func SerialDilution(stockMgPerMl, factor float64, steps int, finalTubeVolumeUl float64) ([]DilutionStep, error) {
	if stockMgPerMl <= 0 || factor <= 1 || steps <= 0 || finalTubeVolumeUl <= 0 {
		return nil, errors.New("invalid serial dilution parameters")
	}
	out := make([]DilutionStep, 0, steps)
	transferUl := finalTubeVolumeUl / factor
	diluentUl := finalTubeVolumeUl - transferUl
	cur := stockMgPerMl
	cum := 1.0
	for i := 1; i <= steps; i++ {
		cur = cur / factor
		cum = cum * factor
		out = append(out, DilutionStep{
			Step:             i,
			CumulativeFactor: round4(cum),
			ConcentrationMg:  round4(cur),
			TransferUl:       round4(transferUl),
			DiluentUl:        round4(diluentUl),
		})
	}
	return out, nil
}

// PlanAliquots calculates how many equal microtubes can be prepared from a stock.
func PlanAliquots(stockMgPerMl, totalVolumeMl, aliquotVolumeUl, deadVolumeUl float64) (AliquotPlan, error) {
	if stockMgPerMl <= 0 || totalVolumeMl <= 0 || aliquotVolumeUl <= 0 || deadVolumeUl < 0 {
		return AliquotPlan{}, errors.New("invalid aliquot parameters")
	}
	usableUl := totalVolumeMl*1000.0 - deadVolumeUl
	if usableUl <= 0 {
		return AliquotPlan{}, errors.New("usable volume must exceed dead volume")
	}
	count := int(math.Floor(usableUl / aliquotVolumeUl))
	residual := totalVolumeMl*1000.0 - float64(count)*aliquotVolumeUl
	massUg := stockMgPerMl * aliquotVolumeUl
	return AliquotPlan{
		Count:              count,
		VolumePerAliquotUl: round4(aliquotVolumeUl),
		MassPerAliquotUg:   round4(massUg),
		ResidualVolumeUl:   round4(residual),
	}, nil
}
