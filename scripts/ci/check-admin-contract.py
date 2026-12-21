import json
from pathlib import Path
import sys

contract = json.loads(Path("packages/api-contracts/openapi.json").read_text())
public = {
    "/v1/admin/login",
    "/v1/admin/enrollment/begin",
    "/v1/admin/enrollment/complete",
}
errors = []
operations = set()

for path, methods in contract["paths"].items():
    for method, operation in methods.items():
        if method not in {"get", "post", "put", "patch", "delete"}:
            continue
        name = operation.get("operationId")
        if not name or name in operations:
            errors.append(f"{method} {path}: missing or duplicate operation ID")
        operations.add(name)
        if path.startswith("/v1/admin/") and path not in public:
            if operation.get("security") != [{"staffBearer": []}]:
                errors.append(f"{method} {path}: staff bearer security required")

for error in errors:
    print(error)
sys.exit(bool(errors))
