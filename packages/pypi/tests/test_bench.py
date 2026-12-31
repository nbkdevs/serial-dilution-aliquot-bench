from vial_dilution_bench import stock_concentration, required_solvent_ml, serial_dilution, plan_aliquots

def test_all():
    s = stock_concentration(10.0, 2.0, 1419.5)
    assert s["mg_per_ml"] == 5.0 and s["ug_per_ml"] == 5000.0
    assert 3.5 < s["millimolar"] < 3.6
    assert required_solvent_ml(10.0, 2.5) == 4.0
    sd = serial_dilution(5.0, 10.0, 3, 1000.0)
    assert len(sd) == 3 and sd[2]["concentration_mg_per_ml"] == 0.005
    assert plan_aliquots(5.0, 2.0, 200.0, 50.0)["count"] == 9
    print("pypi tests passed")

if __name__ == "__main__":
    test_all()
