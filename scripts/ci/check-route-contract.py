import json
import re
import sys
from pathlib import Path

contract = json.loads(Path("packages/api-contracts/openapi.json").read_text())["paths"]
routes = Path("backend/internal/routes/routes.go").read_text().splitlines()
route_call = re.compile(r'\br\.(Get|Post|Put|Patch|Delete)\("([^"]+)"')
registered = set()
prefix = ""
for line in routes:
    if 'router.Route("/v1/admin"' in line:
        prefix = "/v1/admin"
    elif 'router.Route("/v1"' in line:
        prefix = "/v1"
    elif prefix == "/v1/admin" and line == "\t\t})":
        prefix = ""
    match = route_call.search(line)
    if match:
        method, path = match.groups()
        full_path = path if path.startswith("/v1/") else prefix + path
        if full_path.startswith("/v1/"):
            registered.add((full_path, method.lower()))

documented = {(path, method) for path, methods in contract.items()
              for method in methods if method in {"get", "post", "put", "patch", "delete"}}
missing = sorted(registered - documented)
for path, method in missing:
    print(f"Missing OpenAPI operation: {method.upper()} {path}")
sys.exit(bool(missing))
