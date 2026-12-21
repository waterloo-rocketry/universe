from pathlib import Path

import pytest
from strictyaml import load as strict_load
from strictyaml.exceptions import StrictYAMLError

from gen_parsley import models
from gen_parsley.errors import RocketCANError
from gen_parsley.parse import _validate_rocketcan, load_rocketcan, parse_model


# ---------------------------------------------------------------- RocketCANError


def test_rocketcan_error_message_includes_path():
    err = RocketCANError("messages[2].field[0]", "missing key name")

    assert isinstance(err, ValueError)
    assert err.path == "messages[2].field[0]"
    assert str(err) == "messages[2].field[0]: missing key name"


# ---------------------------------------------------------------- ints


def _ref(index):
    return parse_model(models.RefField, {"ref": "ts", "index": index})


@pytest.mark.parametrize(
    ("text", "expected"),
    [
        ("12", 12),
        ("0x1F", 31),
        ("0X1f", 31),
        ("-3", -3),
        ("0", 0),
        ("-0x10", -16),
    ],
)
def test_int_accepts_decimal_and_hex(text, expected):
    assert _ref(text).index == expected


@pytest.mark.parametrize(
    "text",
    ["1f", "1.5", "zz", "010", "0b11", "0o17", " 12 ", "1_000", ""],
)
def test_int_rejects_invalid_strings(text):
    with pytest.raises(RocketCANError, match=r"^root\.index: invalid integer"):
        _ref(text)


@pytest.mark.parametrize("value", [True, 1.0, None, ["1"]])
def test_int_rejects_non_int_values(value):
    with pytest.raises(RocketCANError, match=r"^root\.index: "):
        _ref(value)


def test_int_accepts_python_int():
    assert _ref(12).index == 12


def test_optional_int_invalid_value_raises_instead_of_returning_none():
    with pytest.raises(RocketCANError, match=r"^root\.bytes: invalid integer 'zz'"):
        parse_model(models.Field, {"name": "x", "type": "uint", "bytes": "zz"})


# ---------------------------------------------------------------- strings, null and lists


@pytest.mark.parametrize("value", [5, ["x"]])
def test_str_rejects_non_string_values(value):
    with pytest.raises(RocketCANError, match=r"^root\.name: Input should be a valid string"):
        parse_model(models.Field, {"name": value, "type": "uint"})


def test_null_becomes_none():
    message = parse_model(models.Message, _message_doc(metadata="null"))
    assert message.metadata is None


def test_list_rejects_non_list_value():
    with pytest.raises(RocketCANError, match=r"^root\.fields: Input should be a valid list"):
        parse_model(models.Message, _message_doc(fields="0x10"))


def test_list_element_error_path_ends_with_index():
    with pytest.raises(RocketCANError, match=r"^root\.members\[1\]\.value: invalid integer"):
        parse_model(
            models.Enum,
            {"name": "S", "prefix": "S", "members": [{"name": "A", "value": "0"}, {"name": "B", "value": "zz"}]},
        )


@pytest.mark.parametrize("value", ["field: a", ["name"], 5])
def test_model_rejects_non_mapping_input(value):
    with pytest.raises(RocketCANError, match=r"^root: Input should be a valid dictionary"):
        parse_model(models.Field, value)


# ---------------------------------------------------------------- keys


def test_accepts_hyphenated_key():
    assert parse_model(models.EnumValue, {"name": "A", "value": "0", "doc-link": "x"}).doc_link == "x"


def test_accepts_underscored_key():
    assert parse_model(models.EnumValue, {"name": "A", "value": "0", "doc_link": "x"}).doc_link == "x"


def test_rejects_both_spellings():
    with pytest.raises(RocketCANError, match=r"^root\.doc_link: Extra inputs are not permitted"):
        parse_model(models.EnumValue, {"name": "A", "value": "0", "doc-link": "x", "doc_link": "y"})


def test_rejects_unknown_key_typo():
    with pytest.raises(RocketCANError, match=r"^root\.idnex: Extra inputs are not permitted"):
        parse_model(models.RefField, {"ref": "ts", "idnex": "2"})


def test_missing_required_key_names_yaml_key_and_path():
    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.id: Field required"):
        parse_model(models.Message, {"name": "x"}, where="root.messages[0]")


def test_missing_optional_keys_use_defaults():
    message = parse_model(models.Message, {"name": "x", "id": "1"})
    assert (message.desc, message.metadata, message.fields) == ("", None, [])


# ---------------------------------------------------------------- Literal


@pytest.mark.parametrize("value", ["uint", "enum", "raw", "ascii", "int", "bitfield"])
def test_field_type_accepts_each_literal_value(value):
    assert parse_model(models.Field, {"name": "x", "type": value}).type == value


@pytest.mark.parametrize("value", ["bogus", "1"])
def test_field_type_rejects_value_outside_options_with_path(value):
    with pytest.raises(
        RocketCANError,
        match=r"^root\.messages\[0\]\.fields\[0\]\.type: Input should be 'ascii'",
    ):
        parse_model(models.Field, {"name": "x", "type": value}, "root.messages[0].fields[0]")


# ---------------------------------------------------------------- Field or RefField


def _fields(fields):
    return parse_model(models.Message, _message_doc(fields=fields)).fields


def test_ref_mapping_becomes_ref_field():
    assert _fields([{"ref": "ts", "index": "2"}]) == [models.RefField(ref="ts", index=2)]


def test_field_mapping_becomes_field():
    result = _fields([{"name": "state", "type": "enum", "enum": "STATE"}])

    assert result == [models.Field(name="state", type="enum", enum="STATE")]


def test_mixed_entries_keep_order():
    result = _fields([{"name": "a", "type": "raw"}, {"ref": "b", "index": "2"}, {"name": "c", "type": "int"}])

    assert result == [
        models.Field(name="a", type="raw"),
        models.RefField(ref="b", index=2),
        models.Field(name="c", type="int"),
    ]


def test_entry_with_ref_and_field_keys_is_rejected():
    with pytest.raises(RocketCANError, match=r"^root\.fields\[0\]\.name: Extra inputs are not permitted"):
        _fields([{"name": "a", "type": "raw", "ref": "b", "index": "1"}])


def test_bad_field_reports_one_clear_error():
    with pytest.raises(RocketCANError, match=r"^root\.fields\[0\]\.type: Input should be 'ascii'"):
        _fields([{"name": "x", "type": "bogus"}])


def test_non_mapping_field_is_rejected():
    with pytest.raises(RocketCANError, match=r"^root\.fields\[0\]: Input should be a valid dictionary"):
        _fields(["oops"])


# ---------------------------------------------------------------- yaml_path


def test_yaml_paths_are_set_on_nested_objects(rocketcan_doc):
    data = parse_model(models.RocketCAN, rocketcan_doc)

    assert data.yaml_path == "root"
    assert data.sid.fields[1].yaml_path == "root.sid.fields[1]"
    assert data.message_fields[0].yaml_path == "root.message-fields[0]"
    assert data.messages[0].metadata.yaml_path == "root.messages[0].metadata"
    assert data.messages[0].fields[1].yaml_path == "root.messages[0].fields[1]"


def test_yaml_path_is_ignored_by_equality():
    assert parse_model(models.RefField, {"ref": "ts", "index": "2"}, "a") == models.RefField(ref="ts", index=2)


@pytest.mark.parametrize("key", ["yaml-path", "yaml_path", "_yaml_path"])
def test_yaml_path_cannot_be_set_from_yaml(key):
    with pytest.raises(RocketCANError, match="Extra inputs are not permitted"):
        parse_model(models.Field, {"name": "state", "type": "uint", key: "fake"})


# ---------------------------------------------------------------- RocketCAN models


def _message_doc(**overrides):
    doc = {"name": "LEDS_OFF", "id": "0x20", "fields": []}
    doc.update(overrides)
    return doc


EXPECTED_DOC_ROCKETCAN = models.RocketCAN(
    sid=models.SID(fields=[
        models.SIDField(name="prio", index=1, bits=2, type="enum", enum="STATE"),
        models.SIDField(name="message_type", index=2, bits=7, type="message_type"),
        models.SIDField(name="board_type", index=3, bits=6, type="enum", enum="STATE"),
        models.SIDField(name="board_inst", index=4, bits=6, type="enum", enum="STATE"),
        models.SIDField(name="metadata", index=5, bits=8, type="metadata"),
    ]),
    message_fields=[models.Field(id="ts", name="state", type="enum", enum="STATE", bytes=1)],
    messages=[
        models.Message(
            name="LEDS_OFF",
            desc="turn off",
            id=32,
            metadata=models.Field(name="ts", type="uint", bytes=1),
            fields=[
                models.Field(name="state", type="enum", enum="STATE", bytes=1, index=1),
                models.RefField(ref="ts", index=2),
            ],
        )
    ],
    enums=[
        models.Enum(
            name="STATE",
            prefix="S",
            members=[models.EnumValue(name="OFF", value=0, doc_link="http://x")],
        )
    ],
    bitfields=[
        models.Bitfield(
            name="FLAGS",
            prefix="F",
            bits=[models.BitfieldBit(name="B0", bit=0)],
        )
    ],
)


def test_full_rocketcan_document_converts_to_models(rocketcan_doc):
    assert parse_model(models.RocketCAN, rocketcan_doc) == EXPECTED_DOC_ROCKETCAN


def test_getters_use_keys_and_report_internal_misses(rocketcan_doc):
    rocketcan_doc["message_fields"][0]["id"] = "shared"
    data = parse_model(models.RocketCAN, rocketcan_doc)
    assert data.get_enum("STATE").name == "STATE"
    assert data.get_bitfield("FLAGS").name == "FLAGS"
    assert data.get_message_field("shared").name == "state"
    with pytest.raises(KeyError, match="MISSING"):
        data.get_enum("MISSING")


def test_validation_reports_missing_enum_at_reference(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"][0]["enum"] = "MISSING"

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.fields\[0\]\.enum: cannot find enum"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_validation_reports_missing_bitfield_at_reference(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"][0] = {
        "name": "flags", "type": "bitfield", "bitfield": "MISSING", "bytes": "1", "index": "1"
    }

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.fields\[0\]\.bitfield: cannot find bitfield"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_validation_reports_missing_width_before_render(rocketcan_doc):
    del rocketcan_doc["messages"][0]["fields"][0]["bytes"]

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.fields\[0\]\.bytes: field requires"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_validation_reports_duplicate_definition_at_second_entry(rocketcan_doc):
    rocketcan_doc["enums"].append(rocketcan_doc["enums"][0].copy())

    with pytest.raises(RocketCANError, match=r"^root\.enums\[1\]\.name: duplicate name 'STATE'"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_parser_rejects_multiple_metadata_fields(rocketcan_doc):
    rocketcan_doc["messages"][0]["metadata"] = [{"name": "extra", "type": "uint"}]
    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.metadata: Input should be a valid dictionary"):
        parse_model(models.RocketCAN, rocketcan_doc)


def test_validation_reports_missing_sid_field(rocketcan_doc):
    rocketcan_doc["sid"] = {}

    with pytest.raises(RocketCANError, match=r"^root\.sid\.fields: at least one SID field"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_sid_fields_default_to_empty_list():
    assert parse_model(models.SID, {}) == models.SID()


def test_rocketcan_missing_sid_reports_root_path(rocketcan_doc):
    del rocketcan_doc["sid"]

    with pytest.raises(RocketCANError, match=r"^root\.sid: Field required"):
        parse_model(models.RocketCAN, rocketcan_doc)


def test_nested_missing_type_reports_full_path(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"] = [{"name": "state"}]

    with pytest.raises(
        RocketCANError,
        match=r"^root\.messages\[0\]\.fields\[0\]\.type: Field required",
    ):
        parse_model(models.RocketCAN, rocketcan_doc)


def test_nested_invalid_int_reports_full_path(rocketcan_doc):
    rocketcan_doc["messages"][0]["id"] = "zz"

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.id: invalid integer"):
        parse_model(models.RocketCAN, rocketcan_doc)


def test_enum_member_missing_value_is_rejected():
    with pytest.raises(RocketCANError, match=r"^root\.members\[0\]\.value: Field required"):
        parse_model(models.Enum, {"name": "S", "prefix": "S", "members": [{"name": "OFF"}]})


def test_enum_member_old_id_is_rejected():
    with pytest.raises(RocketCANError, match=r"^root\.members\[0\]\.id: Extra inputs are not permitted"):
        parse_model(models.Enum, {"name": "S", "prefix": "S", "members": [{"name": "OFF", "value": "0", "id": "0"}]})


def test_bit_with_explicit_offset_key_is_rejected():
    bitfield_doc = {
        "name": "FLAGS",
        "prefix": "F",
        "bits": [{"name": "B0", "bit": "0", "offset": "0"}],
    }

    with pytest.raises(RocketCANError, match=r"^root\.bits\[0\]\.offset: Extra inputs are not permitted"):
        parse_model(models.Bitfield, bitfield_doc)


# ---------------------------------------------------------------- load_rocketcan


def _write_yaml(tmp_path: Path, text: str, name: str = "rocketcan.yaml") -> Path:
    path = tmp_path / name
    path.write_text(text, encoding="utf-8")
    return path


def test_load_rocketcan_accepts_str_path(tmp_path, rocketcan_yaml):
    path = _write_yaml(tmp_path, rocketcan_yaml)

    assert load_rocketcan(str(path)) == EXPECTED_DOC_ROCKETCAN


def test_load_rocketcan_accepts_path_object(tmp_path, rocketcan_yaml):
    path = _write_yaml(tmp_path, rocketcan_yaml)

    assert load_rocketcan(path) == EXPECTED_DOC_ROCKETCAN


def test_load_rocketcan_accepts_null_metadata(tmp_path, rocketcan_yaml):
    text = rocketcan_yaml.replace(
        "    metadata:\n      name: ts\n      type: uint\n      bytes: 1",
        "    metadata: null",
    )
    data = load_rocketcan(_write_yaml(tmp_path, text))
    assert data.messages[0].metadata is None


@pytest.mark.parametrize("index", ["0", "-1"])
def test_validation_rejects_nonpositive_field_index(index, rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"][0]["index"] = index
    with pytest.raises(RocketCANError, match=r"fields\[0\]\.index: index must be positive"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_validation_rejects_duplicate_field_indexes(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"][1]["index"] = "1"
    with pytest.raises(RocketCANError, match=r"fields\[1\]\.index: duplicate index"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_validation_rejects_missing_sid_enum(rocketcan_doc):
    rocketcan_doc["sid"]["fields"][0]["enum"] = "MISSING"
    with pytest.raises(RocketCANError, match=r"sid\.fields\[0\]\.enum: cannot find enum"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_load_rocketcan_validates_before_generation(tmp_path, rocketcan_yaml):
    text = rocketcan_yaml.replace("        enum: STATE\n        bytes: 1", "        enum: MISSING\n        bytes: 1")
    path = _write_yaml(tmp_path, text)

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.fields\[0\]\.enum: cannot find enum"):
        load_rocketcan(path)


def test_validation_reports_missing_shared_field_reference(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"] = [{"ref": "missing", "index": "1"}]
    with pytest.raises(RocketCANError, match=r"root\.messages\[0\]\.fields\[0\]\.ref: cannot find message field"):
        _validate_rocketcan(parse_model(models.RocketCAN, rocketcan_doc))


def test_strictyaml_returns_scalars_as_strings(rocketcan_yaml):
    data = strict_load(rocketcan_yaml).data

    assert data["messages"][0]["id"] == "0x20"
    assert data["sid"]["fields"][0]["bits"] == "2"


def test_load_rocketcan_rejects_unknown_key_with_path(tmp_path, rocketcan_yaml):
    text = rocketcan_yaml.replace("    id: 0x20\n", "    id: 0x20\n    colour: red\n")
    path = _write_yaml(tmp_path, text)

    with pytest.raises(RocketCANError, match=r"^root\.messages\[0\]\.colour: Extra inputs are not permitted"):
        load_rocketcan(path)


def test_load_rocketcan_malformed_yaml_error_names_file(tmp_path):
    path = _write_yaml(tmp_path, "messages:\n  - name: [unclosed\n", name="broken.yaml")

    with pytest.raises(StrictYAMLError, match="broken.yaml"):
        load_rocketcan(path)


def test_validation_accepts_shared_field_without_id(rocketcan_doc):
    del rocketcan_doc["message_fields"][0]["id"]
    rocketcan_doc["messages"][0]["fields"] = []
    data = parse_model(models.RocketCAN, rocketcan_doc)

    _validate_rocketcan(data)
    assert data.message_fields[0].id is None


@pytest.mark.parametrize(('change', 'error'), [
    (lambda d: d['message_fields'][0].update(bytes='0'), 'byte width must be positive'),
    (lambda d: d['message_fields'][0].pop('enum'), 'enum field requires an enum name'),
    (lambda d: d['message_fields'][0].update(type='bitfield', bitfield=None), 'bitfield field requires a bitfield name'),
    (lambda d: d['sid']['fields'][0].update(index='0'), 'index must be positive'),
    (lambda d: d['sid']['fields'][0].update(enum='MISSING'), 'cannot find enum'),
    (lambda d: d['sid']['fields'][0].pop('enum'), 'enum field requires an enum name'),
])
def test_validation_edge_cases(change, error, rocketcan_doc):
    change(rocketcan_doc)
    data = parse_model(models.RocketCAN, rocketcan_doc)
    with pytest.raises(RocketCANError, match=error):
        _validate_rocketcan(data)


def test_sid_get_field_missing():
    with pytest.raises(KeyError):
        models.SID().get_field('missing')
