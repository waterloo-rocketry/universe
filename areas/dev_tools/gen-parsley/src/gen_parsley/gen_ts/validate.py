"""Type-check generated TypeScript in the parsley-ts project."""

import json
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

from gen_parsley.errors import ValidationError

GENERATED_FILES = ("messageTypes.ts", "messageDefs.ts")


def _find_parsley_project() -> Path:
    override = os.environ.get("GEN_PARSLEY_TS_PROJECT")
    if override:
        project = Path(override).resolve()
    else:
        src = Path(__file__).resolve().parent.parent.parent
        if not src.match("areas/dev_tools/gen-parsley/src"):
            raise ValidationError(
                "Could not find parsley-ts. Set GEN_PARSLEY_TS_PROJECT to the "
                "parsley-ts project directory."
            )
        project = src.parents[2] / "sw_libs" / "parsley-ts"

    if not (
        (project / "src").is_dir()
        and (project / "package.json").is_file()
        and (project / "tsconfig.json").is_file()
    ):
        raise ValidationError(
            f"Could not find the parsley-ts project at '{project}'. Set "
            "GEN_PARSLEY_TS_PROJECT to a directory containing src, package.json, "
            "and tsconfig.json for parsley-ts."
        )
    return project


def _run_tsc(node: str, tsc: Path, root: Path) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run(
            [node, str(tsc), "--noEmit", "--pretty", "false", "--project", "."],
            cwd=root,
            capture_output=True,
            encoding="utf-8",
            errors="replace",
        )
    except OSError as exc:
        raise ValidationError(f"Could not launch Node.js at '{node}' ({exc}).") from exc


def validate_typescript(out_dir: Path) -> str | None:
    """Run the parsley-ts type check with the generated files and return the compiler version."""
    files = [out_dir / name for name in GENERATED_FILES]
    missing = [str(file) for file in files if not file.is_file()]
    if missing:
        raise ValidationError(
            f"Missing generated files ({', '.join(missing)}). Run generation before validating."
        )

    node = shutil.which("node")
    if node is None:
        raise ValidationError("Node.js was not found on PATH. Install Node.js to use --validate.")

    project = _find_parsley_project()
    typescript = project / "node_modules" / "typescript"
    tsc = typescript / "bin" / "tsc"
    if not tsc.is_file():
        raise ValidationError(
            f"Could not find TypeScript in '{project}'. Run npm ci --include=dev "
            "in that project directory to install the parsley-ts dependencies."
        )

    try:
        # Keep node_modules in the parent project so tsc can resolve dependencies.
        with tempfile.TemporaryDirectory(dir=project, prefix="gen-parsley-") as temporary:
            root = Path(temporary)
            src = root / "src"
            shutil.copytree(project / "src", src)
            shutil.copyfile(project / "package.json", root / "package.json")
            shutil.copyfile(project / "tsconfig.json", root / "tsconfig.json")
            for file in files:
                shutil.copyfile(file, src / file.name)
            result = _run_tsc(node, tsc, root)
    except OSError as exc:
        raise ValidationError(
            f"Could not use a temporary project in '{project}' for TypeScript validation ({exc})."
        ) from exc

    if result.returncode:
        diagnostics = (result.stdout + result.stderr).strip()
        for file in files:
            diagnostics = diagnostics.replace(f"src/{file.name}(", f"{file.resolve()}(")
        detail = diagnostics or f"tsc exited with status {result.returncode}."
        raise ValidationError(f"TypeScript validation failed in '{project}'.\n{detail}")

    try:
        metadata = json.loads((typescript / "package.json").read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return None
    version = metadata.get("version") if isinstance(metadata, dict) else None

    if isinstance(version, str):
        return f"type-check passed (TypeScript {version})"
    else:
        return "TypeScript type-check passed"

