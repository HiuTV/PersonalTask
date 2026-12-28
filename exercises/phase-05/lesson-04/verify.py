"""Compare a real handler with the same handler after a simulated breaking change."""
import json
from pathlib import Path
import shutil
import subprocess as sp
import tempfile

HERE = Path(__file__).resolve().parent
SOURCE = HERE.parents[2] / "backend"
BIN = HERE / "node_modules/.bin"


def verify(work):
    for name in ("openapi.json", "client.ts", "tsconfig.json", "check.mjs"):
        shutil.copy(HERE / name, work)
    backend = work / "backend"
    shutil.copytree(SOURCE / "internal", backend / "internal")
    for name in ("go.mod", "go.sum"):
        shutil.copy(SOURCE / name, backend)
    shutil.copy(HERE / "probe.go", backend)
    model = backend / "internal/task/service.go"

    def generate():
        sp.run([BIN / "openapi-typescript", "openapi.json", "-o", "contract.d.ts"],
               cwd=work, check=True)

    def probe():
        return sp.check_output(["go", "run", "probe.go"], cwd=backend, text=True)

    generate()
    if (work / "contract.d.ts").read_bytes() != (HERE / "contract.d.ts").read_bytes():
        raise RuntimeError("Generated types are stale. Run npm run generate.")
    original = probe()
    model.write_text(model.read_text().replace('json:"id"', 'json:"task_id"', 1))
    changed = probe()
    sp.run([BIN / "tsc"], cwd=work, check=True)
    print("PASS old schema + old client compile despite changed Go", flush=True)
    sp.run(["node", "check.mjs"], cwd=work, check=True, text=True,
           input=json.dumps([json.loads(original), json.loads(changed)]))

    spec = json.loads((work / "openapi.json").read_text())
    task = spec["components"]["schemas"]["Task"]
    task["properties"]["task_id"] = task["properties"].pop("id")
    task["required"][task["required"].index("id")] = "task_id"
    (work / "openapi.json").write_text(json.dumps(spec))
    generate()
    result = sp.run([BIN / "tsc", "--noEmit"], cwd=work, text=True, capture_output=True)
    if result.returncode == 0 or "Property 'id' does not exist" not in result.stdout:
        raise RuntimeError("Expected missing id compile error: " + result.stdout)
    print("PASS regenerated schema rejects old client:", result.stdout.splitlines()[0])


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(dir=HERE) as tmp:
        verify(Path(tmp))
