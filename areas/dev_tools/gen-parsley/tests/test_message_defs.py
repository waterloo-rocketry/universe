import pytest

from gen_parsley import models
from gen_parsley.errors import RocketCANError
from gen_parsley.gen_ts import message_defs, message_types
from gen_parsley.parse import parse_model, _validate_rocketcan, load_rocketcan


def test_renderer_orders_fields_by_index(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"].reverse()
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)
    result = message_defs.render(data)
    assert result.index("new Enum('state', 8, STATE)") < result.index("    MSG_FIELD_TS,")


def test_renderer_uses_sid_types_indexes_and_widths(rocketcan_doc):
    rocketcan_doc["sid"]["fields"][4]["bits"] = "12"
    rocketcan_doc["sid"]["fields"].reverse()
    del rocketcan_doc["messages"][0]["metadata"]["bytes"]
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)
    result = message_defs.render(data)
    assert "PRIO = new Enum('prio', 2, STATE)" in result
    assert "MESSAGE_TYPE = new Enum('message_type', 7, msg_type)" in result
    assert "METADATA = new Numeric('metadata', 12)" in result
    assert "new Numeric('ts', 12, 1, false)" in result
    assert result.index("PRIO =") < result.index("MESSAGE_TYPE =") < result.index("METADATA =")
    types = message_types.render(data)
    assert "export const msg_prio = STATE" not in types


def test_renderer_rejects_unsupported_sid_order(rocketcan_doc):
    rocketcan_doc["sid"]["fields"][0]["index"] = "2"
    rocketcan_doc["sid"]["fields"][1]["index"] = "1"
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)
    with pytest.raises(RocketCANError, match="SID fields must match parsley-ts order and roles"):
        message_defs.render(data)


def test_renderer_rejects_metadata_width_mismatch(rocketcan_doc):
    rocketcan_doc["messages"][0]["metadata"]["bytes"] = "2"
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)
    with pytest.raises(RocketCANError, match="metadata width must match SID metadata width"):
        message_defs.render(data)


def test_renderer_uses_validated_metadata_default(tmp_path, rocketcan_yaml):
    text = rocketcan_yaml.replace("      bytes: 1\n    fields:", "    fields:")
    path = tmp_path / "rocketcan.yaml"
    path.write_text(text, encoding="utf-8")
    data = load_rocketcan(path)

    assert "new Numeric('ts', 8, 1, false)" in message_defs.render(data)


def test_renderer_omits_null_metadata_argument(rocketcan_doc):
    rocketcan_doc["messages"][0]["metadata"] = None
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    result = message_defs.render(data)
    assert (
        "export const LEDS_OFF = defineMessage([\n"
        "    new Enum('state', 8, STATE),\n"
        "    MSG_FIELD_TS,\n"
        "])"
    ) in result


def test_renderer_generates_shared_fields(rocketcan_doc):
    rocketcan_doc["message_fields"].extend([
        {"id": "timestamp", "name": "TIMESTAMP", "type": "uint", "bytes": "3"},
        {"id": "count", "name": "COUNT", "type": "uint", "bytes": "1"},
    ])
    rocketcan_doc["messages"][0]["fields"] = [{"ref": "timestamp", "index": "1"}, {"ref": "count", "index": "2"}]
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    result = message_defs.render(data)
    assert "MSG_FIELD_TIMESTAMP = new Numeric('timestamp', 24, 1 / 1000, false, true, 's')" in result
    assert "MSG_FIELD_COUNT = new Numeric('count', 8, 1, false)" in result
    assert "    MSG_FIELD_TIMESTAMP,\n    MSG_FIELD_COUNT," in result


def test_renderer_skips_shared_fields_without_ids(rocketcan_doc):
    del rocketcan_doc["message_fields"][0]["id"]
    rocketcan_doc["messages"][0]["fields"] = []
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    assert "MSG_FIELD_" not in message_defs.render(data)


@pytest.mark.parametrize("field_type", ["ascii", "raw"])
def test_renderer_uses_bits_for_ascii_fields(field_type, rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"] = [
        {"name": "text", "type": field_type, "bytes": "6", "index": "1"}
    ]
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    assert "new ASCII('text', 48)" in message_defs.render(data)


def test_renderer_generates_signed_numeric_for_int_fields(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"] = [
        {"name": "RSSI", "type": "int", "bytes": "1", "index": "1"}
    ]
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    assert "new Numeric('rssi', 8, 1, true)" in message_defs.render(data)


def test_renderer_generates_bitfield_with_nominal_value_and_offsets(rocketcan_doc):
    rocketcan_doc["messages"][0]["fields"] = [
        {
            "name": "STATUS_FLAGS",
            "type": "bitfield",
            "bitfield": "FLAGS",
            "bytes": "2",
            "index": "1",
        }
    ]
    data = parse_model(models.RocketCAN, rocketcan_doc)
    _validate_rocketcan(data)

    assert "new Bitfield('status_flags', 16, 'F_NOMINAL', FLAGS_offset)" in message_defs.render(data)


def test_generator_rejects_invalid_field_input(rocketcan_doc):
    data = parse_model(models.RocketCAN, rocketcan_doc)
    with pytest.raises(TypeError, match='Expected Field or RefField'):
        message_defs._field(object(), data)
    with pytest.raises(AssertionError):
        message_defs._field(models.Field.model_construct(name='bad', type='bad', bytes=1), data)


def test_generator_rejects_nonpositive_sid_width(rocketcan_doc):
    rocketcan_doc['sid']['fields'][0]['bits'] = '0'
    with pytest.raises(RocketCANError, match='SID field widths must be positive'):
        message_defs.render(parse_model(models.RocketCAN, rocketcan_doc))


def test_generator_rejects_non_byte_aligned_ascii_metadata(rocketcan_doc):
    rocketcan_doc['sid']['fields'][-1]['bits'] = '7'
    rocketcan_doc['messages'][0]['metadata'] = {'name': 'text', 'type': 'ascii'}
    with pytest.raises(RocketCANError, match='ASCII metadata requires a whole-byte width'):
        message_defs.render(parse_model(models.RocketCAN, rocketcan_doc))
