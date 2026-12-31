"""Laboratory stock concentration, molarity, serial dilution, and aliquot calculations.
For laboratory research use only. Not medical advice.
"""
from math import floor

def _r4(v: float) -> float:
    return round(float(v), 4)

def stock_concentration(vial_mass_mg: float, solvent_volume_ml: float, molecular_weight_da: float = 0.0) -> dict:
    if vial_mass_mg <= 0 or solvent_volume_ml <= 0:
        raise ValueError("vial_mass_mg and solvent_volume_ml must be positive")
    if molecular_weight_da < 0:
        raise ValueError("molecular_weight_da cannot be negative")
    mg_per_ml = vial_mass_mg / solvent_volume_ml
    mm = (mg_per_ml / molecular_weight_da) * 1000.0 if molecular_weight_da > 0 else 0.0
    return {
        "vial_mass_mg": _r4(vial_mass_mg),
        "solvent_volume_ml": _r4(solvent_volume_ml),
        "mg_per_ml": _r4(mg_per_ml),
        "ug_per_ml": _r4(mg_per_ml * 1000.0),
        "millimolar": _r4(mm),
        "micromolar": _r4(mm * 1000.0),
    }

def required_solvent_ml(vial_mass_mg: float, target_mg_per_ml: float) -> float:
    if vial_mass_mg <= 0 or target_mg_per_ml <= 0:
        raise ValueError("vial_mass_mg and target_mg_per_ml must be positive")
    return _r4(vial_mass_mg / target_mg_per_ml)

def serial_dilution(stock_mg_per_ml: float, factor: float, steps: int, final_tube_volume_ul: float = 1000.0) -> list:
    if stock_mg_per_ml <= 0 or factor <= 1 or steps <= 0 or final_tube_volume_ul <= 0:
        raise ValueError("Invalid serial dilution parameters")
    transfer_ul = final_tube_volume_ul / factor
    diluent_ul = final_tube_volume_ul - transfer_ul
    rows = []
    cur, cum = stock_mg_per_ml, 1.0
    for step in range(1, steps + 1):
        cur /= factor
        cum *= factor
        rows.append({
            "step": step,
            "cumulative_factor": _r4(cum),
            "concentration_mg_per_ml": _r4(cur),
            "transfer_ul": _r4(transfer_ul),
            "diluent_ul": _r4(diluent_ul),
        })
    return rows

def plan_aliquots(stock_mg_per_ml: float, total_volume_ml: float, aliquot_volume_ul: float, dead_volume_ul: float = 50.0) -> dict:
    if stock_mg_per_ml <= 0 or total_volume_ml <= 0 or aliquot_volume_ul <= 0 or dead_volume_ul < 0:
        raise ValueError("Invalid aliquot parameters")
    usable = total_volume_ml * 1000.0 - dead_volume_ul
    if usable <= 0:
        raise ValueError("Usable volume must exceed dead volume")
    count = floor(usable / aliquot_volume_ul)
    return {
        "count": count,
        "volume_per_aliquot_ul": _r4(aliquot_volume_ul),
        "mass_per_aliquot_ug": _r4(stock_mg_per_ml * aliquot_volume_ul),
        "residual_volume_ul": _r4(total_volume_ml * 1000.0 - count * aliquot_volume_ul),
    }
