from pathlib import Path
import re
import sys

root = Path(__file__).resolve().parents[2]
excluded = {"node_modules", ".next", ".git", ".dart_tool", "build", "target", "dist", "generated", "dbgen", "admindbgen", "librarydbgen", "messagingdbgen", "storagedbgen", "sharingdbgen", "billingdbgen", "activitydbgen", "gen"}
extensions = {".go", ".ts", ".tsx", ".dart", ".rs", ".css"}
violations = []

for base in ("backend", "apps", "packages"):
    for path in (root / base).rglob("*"):
        relative = path.relative_to(root)
        if any(part in excluded for part in relative.parts) or not path.is_file():
            continue
        if path.suffix not in extensions or path.name.endswith((".g.dart", ".freezed.dart")):
            continue
        if relative.parts[:3] == ("packages", "dart-api-client", "lib"):
            continue
        if relative.parts[:3] in (("apps", "mobile", "android"), ("apps", "mobile", "ios")):
            continue
        if path.name.endswith(".d.ts") or path.name == "next-env.d.ts":
            continue
        content = path.read_text()
        if len(content.splitlines()) > 250:
            violations.append(f"{relative}: exceeds 250 lines")
        if path.suffix == ".go":
            if not (path.parent / "index.go").is_file():
                violations.append(f"{relative}: missing index.go")
            if not re.fullmatch(r"[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)?\.go", path.name):
                violations.append(f"{relative}: invalid Go filename")
            for line in content.splitlines():
                if re.match(r"\s*//(?!go:|line |nolint)", line):
                    violations.append(f"{relative}: source comment")
                    break
            if "services" in relative.parts and re.search(r'fenlow/backend/internal/(controllers|routes|middleware)', content):
                violations.append(f"{relative}: service imports HTTP layer")
            if "repositories" in relative.parts and 'fenlow/backend/internal/services/' in content:
                violations.append(f"{relative}: repository imports service")
        if re.search(r"\.(command|query)\.tsx?$", path.name):
            if not re.fullmatch(r"[a-z][A-Za-z0-9]*\.(command|query)\.tsx?", path.name):
                violations.append(f"{relative}: invalid TypeScript feature filename")
        if path.name == "index.ts":
            exports = re.compile(
                r"""\s*export\s+(?:type\s+)?(?:\{[^{}]*\}|\*(?:\s+as\s+\w+)?)"""
                r"""(?:\s+from\s+["'][^"'\n]+["'])?\s*;?"""
            )
            remaining = content.strip()
            while remaining:
                match = exports.match(remaining)
                if not match:
                    violations.append(f"{relative}: index.ts must contain exports only")
                    break
                remaining = remaining[match.end():].strip()

for message in sorted(set(violations)):
    print(message)
sys.exit(bool(violations))
