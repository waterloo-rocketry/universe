import shutil
import subprocess
import tempfile
from pathlib import Path

import pytest

from gen_parsley.errors import ValidationError
from gen_parsley.gen_ts.generator import Generator
from gen_parsley.gen_ts.validate import _find_parsley_project, validate_typescript
from gen_parsley.parse import load_rocketcan


@pytest.fixture(scope="session")
def rocketcan(pytestconfig):
    path = pytestconfig.getoption("--rocketcan")
    if not path:
        pytest.fail("Pass --rocketcan PATH to supply a RocketCAN YAML file.", pytrace=False)
    yaml = Path(path).resolve()
    if not yaml.is_file():
        pytest.fail(f"RocketCAN YAML file not found: {yaml}", pytrace=False)
    return load_rocketcan(yaml)


@pytest.mark.parametrize("inject_type_error", [False, True])
def test_generated_typescript_typechecks(tmp_path, rocketcan, inject_type_error):
    Generator(tmp_path).generate(rocketcan)
    if inject_type_error:
        definitions = tmp_path / "messageDefs.ts"
        with definitions.open("a", encoding="utf-8") as generated:
            generated.write("\nexport const GEN_PARSLEY_TEST_VALUE: number = 'text';\n")
        with pytest.raises(ValidationError, match="TS2322") as exc:
            validate_typescript(tmp_path)
        assert str(definitions) in str(exc.value)
    else:
        validate_typescript(tmp_path)


def test_generated_typescript_with_parsley_suite(rocketcan):
    node = shutil.which("node")
    if node is None:
        pytest.fail("Node.js was not found on PATH. Install Node.js to run the parsley-ts suite.", pytrace=False)
    project = _find_parsley_project()
    vitest = project / "node_modules" / "vitest" / "vitest.mjs"
    if not vitest.is_file():
        pytest.fail(f"Could not find Vitest in '{project}'. Run npm ci --include=dev there.", pytrace=False)
    if not (project / "tests").is_dir() or not (project / "vitest.config.json").is_file():
        pytest.fail(f"Expected tests/ and vitest.config.json in '{project}'.", pytrace=False)

    # Keep node_modules in the parent project for dependency resolution.
    with tempfile.TemporaryDirectory(dir=project, prefix="gen-parsley-") as tmp:
        root = Path(tmp)
        for directory in ("src", "tests"):
            shutil.copytree(project / directory, root / directory)
        for name in ("package.json", "tsconfig.json", "vitest.config.json"):
            shutil.copyfile(project / name, root / name)
        Generator(root / "src").generate(rocketcan)

        subprocess.run([node, str(vitest), "run"], cwd=root, check=True)
