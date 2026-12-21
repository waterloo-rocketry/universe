from pathlib import Path
from string import Template
from typing import assert_never, cast

from gen_parsley.errors import RocketCANError
from gen_parsley.models import Field, RefField, RocketCAN

_TEMPLATES_DIR = Path(__file__).parent / "templates"
_FILE_TMPL_PATH = _TEMPLATES_DIR / "messageDefs.ts"


def render(data: RocketCAN) -> str:
    # load templates
    with open(_FILE_TMPL_PATH, "r", encoding="utf8") as f:
        FILE_TMPL = Template(f.read())

    # named identifiers in the generated code
    names: dict[str, str] = {}

    msg_types = ["msg_type"]
    msg_types.extend(enum.name for enum in data.enums)
    msg_types.extend(f"{bitfield.name}_offset" for bitfield in data.bitfields)
    import_msg_types = "\n".join(f"    {name}," for name in msg_types)

    sid = sorted(data.sid.fields, key=lambda f: f.index)
    expected = [
        ("prio", "enum"),
        ("message_type", "message_type"),
        ("board_type", "enum"),
        ("board_inst", "enum"),
        ("metadata", "metadata"),
    ]
    if [(f.name, f.type) for f in sid] != expected:
        raise RocketCANError(
            f"{data.sid.yaml_path}.fields",
            "SID fields must match parsley-ts order and roles",
        )
    if any(f.bits <= 0 for f in sid):
        raise RocketCANError(
            f"{data.sid.yaml_path}.fields", "SID field widths must be positive"
        )

    names["prio"] = data.sid.get_field("prio").enum
    names["board_type"] = data.sid.get_field("board_type").enum
    names["board_inst"] = data.sid.get_field("board_inst").enum
    metadata_sid = data.sid.get_field("metadata")

    sid_field_defs = []
    exports = [field.name.upper() for field in sid]
    for field, export in zip(sid, exports):
        sid_field_def = f"export const {export} = "
        if field.type == "metadata":
            sid_field_def += f"new Numeric('{field.name}', {field.bits})"
        else:
            mapping = "msg_type" if field.type == "message_type" else field.enum
            sid_field_def += f"new Enum('{field.name}', {field.bits}, {mapping})"
        sid_field_defs.append(sid_field_def)
    sid_len_sum = " +\n".join(f"    {name}.length" for name in exports)
    sid_fields = f"""\
{"\n".join(sid_field_defs)}
export const MESSAGE_SID_LEN =
{sid_len_sum}"""

    names["MESSAGE_METADATA"] = metadata_sid.name.upper()

    shared_fields = []
    for field in data.message_fields:
        if field.id is None:
            continue
        if field.id == "timestamp":
            # rocketcan does not specify the output name or scale.
            # as a result this is hard-coded into the generator.
            width = cast(int, field.bytes) * 8
            definition = (
                f"new Numeric('{field.id}', {width}, 1 / 1000, false, true, 's')"
            )
        else:
            definition = _field(field, data)
        shared_fields.append(
            f"export const MSG_FIELD_{field.id.upper()} = {definition}"
        )
    msg_shared_fields = "\n".join(shared_fields)

    msg_defs = []
    msg_name_list = []
    for message in data.messages:
        msg_name_list.append(f"    {message.name},")

        msg_fields = "\n".join(
            f"    {_field(field, data)},"
            for field in sorted(message.fields, key=lambda f: f.index)
        )
        if msg_fields:
            msg_fields = f"\n{msg_fields}\n"

        metadata = ""
        if message.metadata is not None:
            meta_field = message.metadata
            if (
                meta_field.bytes is not None
                and meta_field.bytes * 8 != metadata_sid.bits
            ):
                raise RocketCANError(
                    f"{meta_field.yaml_path}.bytes",
                    "metadata width must match SID metadata width",
                )
            if meta_field.type in ("ascii", "raw") and metadata_sid.bits % 8:
                raise RocketCANError(
                    f"{meta_field.yaml_path}.type",
                    "ASCII metadata requires a whole-byte width",
                )
            metadata = ", " + _field(meta_field, data, bit_width=metadata_sid.bits)

        msg_defs.append(
            f"export const {message.name} = defineMessage([{msg_fields}]{metadata})"
        )

    return FILE_TMPL.substitute(
        imports_msg_types=import_msg_types,
        sid_fields=sid_fields,
        msg_fields=msg_shared_fields,
        msg_definitions="\n\n".join(msg_defs),
        msg_name_list="\n".join(msg_name_list),
        **{f"name_{key}": name for key, name in names.items()},
    )


def _field(
    field: Field | RefField, data: RocketCAN, *, bit_width: int | None = None
) -> str:
    if isinstance(field, Field):
        name = field.name.lower()
        size = cast(int, field.bytes) * 8 if bit_width is None else bit_width
        match field.type:
            case "ascii":
                return f"new ASCII('{name}', {size})"
            case "bitfield":
                bitfield = data.get_bitfield(cast(str, field.bitfield))
                # assuming default bitfield string is *_NOMINAL
                bitfield_default = f"{bitfield.prefix}_NOMINAL"
                return f"new Bitfield('{name}', {size}, '{bitfield_default}', {field.bitfield}_offset)"
            case "enum":
                return f"new Enum('{name}', {size}, {field.enum})"
            case "int":
                return f"new Numeric('{name}', {size}, 1, true)"
            case "uint":
                return f"new Numeric('{name}', {size}, 1, false)"
            case "raw":
                return f"new ASCII('{name}', {size})"
            case _:
                assert_never(field.type)
    elif isinstance(field, RefField):
        return f"MSG_FIELD_{field.ref.upper()}"

    raise TypeError(f"Expected Field or RefField, got {type(field)}")
