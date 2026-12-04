import argparse
import runpy
import sys
from types import ModuleType

import pytest

from gen_parsley import cli
from gen_parsley.errors import ValidationError


@pytest.fixture
def stub_generator(monkeypatch):
    class StubGenerator:
        def __init__(self, out_dir):
            self.out_dir = out_dir

        def generate(self, data):
            self.out_dir.mkdir(parents=True, exist_ok=True)
            (self.out_dir / 'generated.txt').touch()

        def validate(self):
            raise AssertionError('validate() must not run without --validate')

    module = ModuleType('gen_parsley.gen_stub')
    module.Generator = StubGenerator
    monkeypatch.setitem(sys.modules, module.__name__, module)
    monkeypatch.setattr(cli, 'available_targets', lambda: ['stub'])
    return StubGenerator


def test_cli_paths_and_targets(tmp_path, monkeypatch):
    file = tmp_path / 'schema.yaml'
    file.touch()
    assert cli.file_path(str(file)) == file
    assert cli.folder_path(str(tmp_path)) == tmp_path
    with pytest.raises(argparse.ArgumentTypeError):
        cli.file_path(str(tmp_path))
    with pytest.raises(argparse.ArgumentTypeError):
        cli.folder_path(str(file))
    monkeypatch.setattr(cli, '__file__', str(tmp_path / 'cli.py'))
    (tmp_path / 'gen_example.py').touch()
    (tmp_path / 'helpers.py').touch()
    assert cli.available_targets() == ['example']


def test_cli_generates_typescript_files(tmp_path, monkeypatch, capsys, rocketcan_yaml):
    schema = tmp_path / 'schema.yaml'
    schema.write_text(rocketcan_yaml, encoding='utf-8')
    monkeypatch.setattr(sys, 'argv', ['gen-parsley', str(schema), '--target', 'ts', '--out', str(tmp_path)])
    with pytest.warns(RuntimeWarning, match='found in sys.modules'):
        runpy.run_module('gen_parsley.cli', run_name='__main__')
    assert 'export const MESSAGE_SCHEMAS' in (tmp_path / 'messageDefs.ts').read_text(encoding='utf-8')
    assert (tmp_path / 'messageTypes.ts').is_file()
    assert str(tmp_path) in capsys.readouterr().out


def test_cli_default_output(tmp_path, monkeypatch, rocketcan_yaml, stub_generator):
    schema = tmp_path / 'schema.yaml'
    schema.write_text(rocketcan_yaml, encoding='utf-8')
    # The CLI derives its default output relative to its own module file.
    fake = tmp_path / 'project' / 'src' / 'gen_parsley' / 'cli.py'
    monkeypatch.setattr(cli, '__file__', str(fake))
    monkeypatch.setattr(sys, 'argv', ['gen-parsley', str(schema), '-t', 'stub'])
    cli.main()
    assert (tmp_path / 'project' / 'out' / 'stub' / 'generated.txt').is_file()


def test_cli_module_entrypoint(monkeypatch, capsys):
    monkeypatch.setattr(sys, 'argv', ['gen-parsley', '--help'])
    with pytest.warns(RuntimeWarning, match='found in sys.modules'), pytest.raises(SystemExit) as exc:
        runpy.run_module('gen_parsley.cli', run_name='__main__')
    assert exc.value.code == 0
    assert 'Generative Parsley' in capsys.readouterr().out


def test_cli_without_validate_does_not_validate(tmp_path, monkeypatch, capsys, rocketcan_yaml, stub_generator):
    schema = tmp_path / 'schema.yaml'
    schema.write_text(rocketcan_yaml, encoding='utf-8')

    monkeypatch.setattr(sys, 'argv', ['gen-parsley', str(schema), '-t', 'stub', '-o', str(tmp_path)])
    cli.main()
    assert str(tmp_path) in capsys.readouterr().out


def test_cli_validate_success(tmp_path, monkeypatch, capsys, rocketcan_yaml, stub_generator):
    schema = tmp_path / 'schema.yaml'
    schema.write_text(rocketcan_yaml, encoding='utf-8')
    validation_message = 'validator output from test'
    monkeypatch.setattr(stub_generator, 'validate', lambda self: validation_message)
    monkeypatch.setattr(sys, 'argv', ['gen-parsley', str(schema), '-t', 'stub', '-o', str(tmp_path), '--validate'])
    cli.main()
    out = capsys.readouterr().out
    assert validation_message in out.splitlines()


def test_cli_validate_failure_exits_nonzero_and_leaves_files(
    tmp_path, monkeypatch, capsys, rocketcan_yaml, stub_generator
):
    schema = tmp_path / 'schema.yaml'
    schema.write_text(rocketcan_yaml, encoding='utf-8')
    validation_error = 'generated output failed validation'

    def _fail(self):
        raise ValidationError(validation_error)

    monkeypatch.setattr(stub_generator, 'validate', _fail)
    monkeypatch.setattr(sys, 'argv', ['gen-parsley', str(schema), '-t', 'stub', '-o', str(tmp_path), '--validate'])
    with pytest.raises(SystemExit) as exc:
        cli.main()
    assert exc.value.code == 1
    captured = capsys.readouterr()
    assert validation_error in captured.err
    # Generated files remain on failure.
    assert (tmp_path / 'generated.txt').is_file()


