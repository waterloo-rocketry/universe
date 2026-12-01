import subprocess
from pathlib import Path

import pytest

from gen_parsley.errors import ValidationError
from gen_parsley.gen_ts import validate


def _make_project(path: Path) -> Path:
    (path / "src").mkdir(parents=True)
    (path / "src" / "fields.ts").write_text("export {};\n", encoding="utf-8")
    (path / "src" / "messageDefs.ts").write_text("original\n", encoding="utf-8")
    (path / "package.json").write_text('{"type": "module"}', encoding="utf-8")
    (path / "tsconfig.json").write_text('{"include": ["src"]}', encoding="utf-8")
    typescript = path / "node_modules" / "typescript"
    (typescript / "bin").mkdir(parents=True)
    (typescript / "bin" / "tsc").touch()
    (typescript / "package.json").write_text('{"version": "5.9.3"}', encoding="utf-8")
    return path


@pytest.fixture
def validation_paths(tmp_path, monkeypatch):
    project = _make_project(tmp_path / "parsley ts")
    out_dir = tmp_path / "generated output"
    out_dir.mkdir()
    for name in validate.GENERATED_FILES:
        (out_dir / name).write_text(f"generated {name}\n", encoding="utf-8")
    monkeypatch.setenv("GEN_PARSLEY_TS_PROJECT", str(project))
    monkeypatch.setattr(validate.shutil, "which", lambda _: "node")
    return project, out_dir


def test_find_parsley_project_from_source(monkeypatch, tmp_path):
    areas = tmp_path / "areas"
    project = _make_project(areas / "sw_libs" / "parsley-ts")
    module = areas / "dev_tools/gen-parsley/src/gen_parsley/gen_ts/validate.py"
    monkeypatch.setattr(validate, "__file__", str(module))
    monkeypatch.delenv("GEN_PARSLEY_TS_PROJECT", raising=False)
    assert validate._find_parsley_project() == project


def test_shallow_install_requires_project_override(monkeypatch):
    installed_module = Path(Path(validate.__file__).anchor) / "gp/gen_parsley/gen_ts/validate.py"
    monkeypatch.setattr(validate, "__file__", str(installed_module))
    monkeypatch.delenv("GEN_PARSLEY_TS_PROJECT", raising=False)
    with pytest.raises(ValidationError, match="Set GEN_PARSLEY_TS_PROJECT"):
        validate._find_parsley_project()


def test_validate_missing_generated_files(tmp_path):
    with pytest.raises(ValidationError, match="Missing generated files"):
        validate.validate_typescript(tmp_path)


def test_validate_missing_node(validation_paths, monkeypatch):
    _, out_dir = validation_paths
    monkeypatch.setattr(validate.shutil, "which", lambda _: None)
    with pytest.raises(ValidationError, match="Node.js was not found"):
        validate.validate_typescript(out_dir)


def test_validate_invalid_project_override(validation_paths, monkeypatch):
    project, out_dir = validation_paths
    monkeypatch.setenv("GEN_PARSLEY_TS_PROJECT", str(project / "missing"))
    with pytest.raises(ValidationError, match="Could not find the parsley-ts project"):
        validate.validate_typescript(out_dir)


def test_validate_missing_typescript(validation_paths):
    project, out_dir = validation_paths
    (project / "node_modules/typescript/bin/tsc").unlink()
    with pytest.raises(ValidationError, match="npm ci --include=dev"):
        validate.validate_typescript(out_dir)


@pytest.mark.parametrize("version_available", [True, False])
def test_validate_runs_tsc_in_temporary_project(validation_paths, monkeypatch, version_available):
    project, out_dir = validation_paths
    if not version_available:
        (project / "node_modules/typescript/package.json").unlink()

    def run(args, *, cwd, **kwargs):
        assert args == [
            "node", str(project / "node_modules/typescript/bin/tsc"),
            "--noEmit", "--pretty", "false", "--project", ".",
        ]
        assert cwd.parent == project
        assert not (cwd / "node_modules").exists()
        assert (cwd / "package.json").read_bytes() == (project / "package.json").read_bytes()
        assert (cwd / "tsconfig.json").read_bytes() == (project / "tsconfig.json").read_bytes()
        assert (cwd / "src/fields.ts").is_file()
        for name in validate.GENERATED_FILES:
            assert (cwd / "src" / name).read_bytes() == (out_dir / name).read_bytes()
        return subprocess.CompletedProcess(args, 0, "", "")

    monkeypatch.setattr(validate.subprocess, "run", run)
    message = validate.validate_typescript(out_dir)
    assert isinstance(message, str) and message.strip()
    assert ("5.9.3" in message) == version_available
    assert (project / "src/messageDefs.ts").read_text(encoding="utf-8") == "original\n"
    assert not list(project.glob("gen-parsley-*"))


def test_validate_reports_tsc_errors_with_original_output_path(validation_paths, monkeypatch):
    project, out_dir = validation_paths
    diagnostics = "src/messageDefs.ts(3,7): error TS2322: Type mismatch.\n"

    def run(args, **kwargs):
        return subprocess.CompletedProcess(args, 2, diagnostics, "")

    monkeypatch.setattr(validate.subprocess, "run", run)
    with pytest.raises(ValidationError) as exc:
        validate.validate_typescript(out_dir)
    assert f"{out_dir / 'messageDefs.ts'}(3,7): error TS2322" in str(exc.value)
    assert (out_dir / "messageDefs.ts").is_file()
    assert not list(project.glob("gen-parsley-*"))


def test_validate_wraps_node_launch_failure(validation_paths, monkeypatch):
    project, out_dir = validation_paths

    def run(*args, **kwargs):
        raise PermissionError("access denied")

    monkeypatch.setattr(validate.subprocess, "run", run)
    with pytest.raises(ValidationError, match="Could not launch Node.js.*access denied"):
        validate.validate_typescript(out_dir)
    assert not list(project.glob("gen-parsley-*"))
