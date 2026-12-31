package vialdilutionbench

import "testing"

func TestStockConcentration(t *testing.T) {
	res, err := StockConcentration(10.0, 2.0, 1419.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.MgPerMl != 5.0 || res.UgPerMl != 5000.0 {
		t.Fatalf("unexpected concentration: %+v", res)
	}
	if res.Millimolar < 3.5 || res.Millimolar > 3.6 {
		t.Fatalf("unexpected mM: %+v", res)
	}
}

func TestSerialDilutionAndAliquots(t *testing.T) {
	steps, err := SerialDilution(5.0, 10.0, 3, 1000.0)
	if err != nil || len(steps) != 3 {
		t.Fatalf("serial dilution failed: %v", err)
	}
	if steps[2].ConcentrationMg != 0.005 {
		t.Fatalf("step 3 expected 0.005 got %v", steps[2].ConcentrationMg)
	}
	plan, err := PlanAliquots(5.0, 2.0, 200.0, 50.0)
	if err != nil || plan.Count != 9 {
		t.Fatalf("aliquot plan failed: %+v %v", plan, err)
	}
}
