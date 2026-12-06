import io

import pytest

from sd_card_tool.cli import main
from sd_card_tool.config import load_config
from sd_card_tool.export import export
from sd_card_tool.importer import import_file, parse_filename

CONFIG = load_config()


def test_parses_counter_and_type():
    assert parse_filename("logs/00001.TXT", CONFIG) == (1, 2)


@pytest.mark.parametrize("name", [
    "1.TXT", "00001-1.BIN", "00001.PDF", "08192.BIN", "notes.txt"])
def test_rejects_bad_names(name):
    with pytest.raises(ValueError):
        parse_filename(name, CONFIG)


def blank_card(slots=10):
    return io.BytesIO(bytes(CONFIG.slot_size * slots))


def make_file(tmp_path, name, data):
    path = tmp_path / name
    path.write_bytes(data)
    return path


def test_round_trip_over_two_chunks(tmp_path):
    card = blank_card()
    data = b"x" * CONFIG.data_size + b"end"
    path = make_file(tmp_path, "00001.TXT", data)
    assert import_file(card, path, CONFIG) == (0, 2)

    card.seek(0)
    export(card, CONFIG, tmp_path / "out")
    out = (tmp_path / "out" / "00001.TXT").read_bytes()
    assert out == data.ljust(2 * CONFIG.data_size, b"\0")


def test_appends_after_existing_file(tmp_path):
    card = blank_card()
    import_file(card, make_file(tmp_path, "00001.TXT", b"a"), CONFIG)
    second = make_file(tmp_path, "00002.TXT", b"b")
    assert import_file(card, second, CONFIG) == (1, 1)


def test_skips_corrupt_slot(tmp_path):
    card = blank_card()
    card.write(b"junk")
    path = make_file(tmp_path, "00001.TXT", b"a")
    assert import_file(card, path, CONFIG) == (1, 1)
    assert card.getvalue().startswith(b"junk")


@pytest.mark.parametrize("name", ["00005.TXT", "00003.TXT"])
def test_rejects_duplicate_or_older(tmp_path, name):
    card = blank_card()
    import_file(card, make_file(tmp_path, "00005.TXT", b"a"), CONFIG)
    before = card.getvalue()
    with pytest.raises(ValueError):
        import_file(card, make_file(tmp_path, name, b"b"), CONFIG)
    assert card.getvalue() == before


def test_rejects_file_that_does_not_fit(tmp_path):
    card = blank_card(slots=1)
    path = make_file(tmp_path, "00001.TXT", b"x" * (CONFIG.data_size + 1))
    with pytest.raises(ValueError):
        import_file(card, path, CONFIG)
    assert card.getvalue() == bytes(CONFIG.slot_size)


@pytest.mark.parametrize("answer, code", [("card.img", 0), ("no", 1)])
def test_cli_import_needs_confirmation(tmp_path, answer, code):
    card = make_file(tmp_path, "card.img", bytes(CONFIG.slot_size * 2))
    source = make_file(tmp_path, "00001.TXT", b"hello")
    args = ["import", str(source), str(card), "--confirm", answer]
    assert main(args) == code
    written = card.read_bytes() != bytes(CONFIG.slot_size * 2)
    assert written == (code == 0)


def test_cli_import_refuses_a_missing_target(tmp_path, capsys):
    source = make_file(tmp_path, "00001.TXT", b"hello")
    assert main(["import", str(source), "disk4"]) == 1
    assert "not supported yet" in capsys.readouterr().err
