import json, sys
from . import stock_concentration, serial_dilution, plan_aliquots

def main():
    args = sys.argv[1:]
    cmd = args[0] if args else "stock"
    if cmd == "stock":
        res = stock_concentration(float(args[1]) if len(args) > 1 else 10.0, float(args[2]) if len(args) > 2 else 2.0, float(args[3]) if len(args) > 3 else 0.0)
    elif cmd == "serial":
        res = serial_dilution(float(args[1]) if len(args) > 1 else 5.0, float(args[2]) if len(args) > 2 else 10.0, int(args[3]) if len(args) > 3 else 3)
    elif cmd == "aliquots":
        res = plan_aliquots(float(args[1]) if len(args) > 1 else 5.0, float(args[2]) if len(args) > 2 else 2.0, float(args[3]) if len(args) > 3 else 200.0)
    else:
        raise SystemExit("Usage: vial-dilution-bench [stock|serial|aliquots]")
    print(json.dumps(res, indent=2))
