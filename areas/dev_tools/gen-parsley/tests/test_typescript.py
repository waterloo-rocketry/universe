import os
import shutil
import subprocess
import tempfile
from pathlib import Path

import pytest

from gen_parsley.errors import ValidationError
from gen_parsley.gen_ts.generator import Generator
from gen_parsley.gen_ts.validate import validate_typescript
from gen_parsley.parse import load_rocketcan

PARSLEY = Path(__file__).resolve().parents[3] / "sw_libs" / "parsley-ts"


@pytest.mark.parametrize("inject_type_error", [False, True])
def test_generated_typescript_typechecks(tmp_path, inject_type_error):
    rocketcan = os.environ.get("GEN_PARSLEY_ROCKETCAN")
    if not rocketcan:
        pytest.skip("set GEN_PARSLEY_ROCKETCAN to type-check the parsley-ts package")
    yaml = Path(rocketcan).resolve()
    assert yaml.is_file(), f"RocketCAN file not found: {yaml}"

    Generator(tmp_path).generate(load_rocketcan(yaml))
    if inject_type_error:
        definitions = tmp_path / "messageDefs.ts"
        with definitions.open("a", encoding="utf-8") as generated:
            generated.write("\nexport const GEN_PARSLEY_TEST_VALUE: number = 'text';\n")
        with pytest.raises(ValidationError, match="TS2322") as exc:
            validate_typescript(tmp_path)
        assert str(definitions) in str(exc.value)
    else:
        validate_typescript(tmp_path)


def test_generated_typescript_with_parsley_suite():
    rocketcan = os.environ.get("GEN_PARSLEY_ROCKETCAN")
    if not rocketcan:
        pytest.skip("set GEN_PARSLEY_ROCKETCAN to run the parsley-ts integration suite")

    node = shutil.which("node")
    vitest = PARSLEY / "node_modules" / "vitest" / "vitest.mjs"
    assert node and vitest.is_file(), (
        "install Node.js and parsley-ts dependencies to run the integration suite"
    )
    yaml = Path(rocketcan).resolve()
    assert yaml.is_file(), f"RocketCAN file not found: {yaml}"

    with tempfile.TemporaryDirectory(dir=PARSLEY) as tmp:
        root = Path(tmp)
        for directory in ("src", "tests"):
            shutil.copytree(PARSLEY / directory, root / directory)
        for name in ("package.json", "tsconfig.json", "vitest.config.json"):
            shutil.copy(PARSLEY / name, root / name)
        Generator(root / "src").generate(load_rocketcan(yaml))

        result = subprocess.run(
            [node, str(vitest), "run"], cwd=root, capture_output=True, text=True,
            encoding="utf-8", errors="replace",
        )
        assert result.returncode == 0, result.stdout + result.stderr
