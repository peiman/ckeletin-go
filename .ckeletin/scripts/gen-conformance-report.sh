#!/usr/bin/env bash
# Generate the machine-readable conformance report for ckeletin-go.
#
# Check against the committed target spec before writing any stdout (ENF-005).
# The separate release gate also requires the latest published spec.
# Emits a DETERMINISTIC JSON projection of conformance-mapping.yaml to stdout:
# header (implementation, spec_version), summary totals, and per-requirement
# {status, enforcement_level, evidence, checks, violation_tests,
# violation_evidence}. The spec repo (peiman/ckeletin) aggregates this published
# report instead of hand-authoring conformance/ckeletin-go.yaml (CKSPEC SSOT).
#
# Determinism: yq extracts the DATA (semantics are YAML-spec-defined, so stable
# across yq versions) and python3 canonicalizes the FORMATTING (sorted keys,
# fixed indent). So the committed report is byte-stable regardless of which yq
# version produced it — which is what makes the `task conform` sync-check
# reliable in CI (yq 4.44.6) and locally (any mikefarah yq v4).
#
# There is intentionally NO timestamp in the output: a volatile field would
# break the sync-check. The spec-repo aggregator stamps the fetch date.
#
# Usage: gen-conformance-report.sh [mapping-file]   (default conformance-mapping.yaml)

set -euo pipefail

MAPPING_FILE="${1:-conformance-mapping.yaml}"

yq -o=json '
{
  "implementation": "ckeletin-go",
  "spec_version": .spec_version,
  "scope": "declarations",
  "spec_sha256": .spec_sha256,
  "summary": {
    "total": (.requirements | length),
    "declared": ([.requirements[] | select(.status == "declared")] | length),
    "partial": ([.requirements[] | select(.status == "partial")] | length),
    "deferred": ([.requirements[] | select(.status == "deferred")] | length),
    "not-met": ([.requirements[] | select(.status == "not-met")] | length)
  },
  "requirements": (.requirements | map_values({
    "status": .status,
    "enforcement_level": .enforcement_level,
    "evidence": .evidence,
    "checks": (.checks // []),
    "violation_tests": (.violation_tests // []),
    "violation_evidence": .violation_evidence
  }))
}
' "$MAPPING_FILE" |
    python3 -c '
import json
from pathlib import Path
import re
import sys

report = json.load(sys.stdin)
path = "conformance/requirements.json"
try:
    with open(path, encoding="utf-8") as source:
        spec = json.load(source)
    version = spec["spec_version"]
    digest = spec["content_sha256"]
    ids = [row["id"] for row in spec["requirements"]]
    if (not version or not re.fullmatch("[0-9a-f]{64}", digest)
            or not ids or not all(isinstance(key, str) and key.strip() for key in ids)
            or len(ids) != len(set(ids))):
        raise ValueError("invalid version, digest or requirement IDs")
except (OSError, KeyError, TypeError, ValueError) as error:
    sys.exit(f"Cannot validate {path}: {error}")

if (report["spec_version"], report["spec_sha256"]) != (version, digest):
    sys.exit(f"Mapping version or digest differs from {path}")
expected = set(ids)
actual = set(report["requirements"] or {})
missing = sorted(expected - actual)
extra = sorted(actual - expected)
if missing or extra:
    if missing:
        print("Unmapped requirements:", ", ".join(missing), file=sys.stderr)
    if extra:
        print("Unknown requirements:", ", ".join(extra), file=sys.stderr)
    sys.exit(1)

# Windows can expose a short temporary directory name while resolve()
# expands the file to its long path. Compare both in the same form.
project = Path.cwd().resolve()

def validate_anchor(key, anchor):
    file, sep, symbol = anchor.partition("::")
    path = Path(file).resolve()
    if Path(file).is_absolute() or not path.is_relative_to(project) or not path.is_file():
        sys.exit(f"{key}: dangling anchor {anchor} (ENF-008)")
    if sep:
        declaration = r"^func\s+(?:\([^)]*\)\s+)?" + re.escape(symbol) + r"\s*\("
        if not symbol or not re.search(declaration, path.read_text(encoding="utf-8"), re.M):
            sys.exit(f"{key}: dangling anchor {anchor} (ENF-008)")


report["feedback"] = []
for key, claim in sorted(report["requirements"].items()):
    level = claim["enforcement_level"]
    tests = claim["violation_tests"]
    proof = claim["violation_evidence"] or ""
    if not isinstance(tests, list) or not isinstance(proof, str):
        sys.exit(f"{key}: malformed violation proof (ENF-006)")
    if level != "honor-system" and not tests and not proof.strip():
        sys.exit(f"{key}: claims {level} but has no violation test or evidence (ENF-006)")
    for anchor in tests:
        if not isinstance(anchor, str) or not anchor.strip():
            sys.exit(f"{key}: empty violation test (ENF-006)")
        validate_anchor(key, anchor)
    reasons = {}
    if not any(item.strip() for item in claim["checks"]):
        reasons["missing-check"] = "no automated check is named"
    # ENF-002 leaves feasibility to review. Structural is equally strong.
    if level not in ("compile-time", "structural"):
        reasons["review-enforcement"] = f"review whether stronger enforcement than {level} is feasible"
    if level != "honor-system" and not any(item.strip() for item in claim["violation_tests"]):
        reasons["missing-violation-test"] = "no violation test is named"
    if reasons:
        report["feedback"].append({"id": key, "signals": list(reasons), "reason": "; ".join(reasons.values())})

json.dump(report, sys.stdout, indent=2, sort_keys=True, ensure_ascii=True)
print()
'
