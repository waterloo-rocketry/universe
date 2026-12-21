from collections.abc import Callable, Iterable
from pathlib import Path
from typing import Any

from pydantic import ValidationError
from strictyaml import load

from gen_parsley.errors import RocketCANError
from gen_parsley.models import UNION_TAGS, Field, RefField, RocketCAN, YAMLObject


def load_rocketcan(path: Path | str) -> RocketCAN:
    """
    read and parse a RocketCAN object from a rocketcan.yaml path
    """
    if isinstance(path, str):
        path = Path(path)
    yaml = load(path.read_text(encoding="utf-8"), label=str(path))
    data = parse_model(RocketCAN, yaml.data)
    _validate_rocketcan(data)
    return data


def parse_model[T: YAMLObject](cls: type[T], raw: Any, where: str = "root") -> T:
    """
    build a model from raw yaml data, raising RocketCANError with the yaml path of the first problem
    """
    try:
        result = cls.model_validate(raw)
    except ValidationError as exc:
        # an unknown key is usually a typo of a missing one, so report it first
        error = min(exc.errors(), key=lambda e: e["type"] != "extra_forbidden")
        raise RocketCANError(_error_path(where, error["loc"]), _error_message(error)) from None
    _set_yaml_paths(result, where)
    return result


def _error_path(where: str, loc: tuple[int | str, ...]) -> str:
    path = where
    for part in loc:
        if isinstance(part, int):
            path += f"[{part}]"
        elif part not in UNION_TAGS:
            path += f".{part}"
    return path


def _error_message(error: Any) -> str:
    # our own validators raise ValueError; show their message without pydantic's "Value error, " prefix
    if error["type"] == "value_error":
        return str(error["ctx"]["error"])
    return error["msg"]


def _set_yaml_paths(value: Any, where: str) -> None:
    if isinstance(value, YAMLObject):
        value._yaml_path = where
        for name, info in type(value).model_fields.items():
            _set_yaml_paths(getattr(value, name), f"{where}.{info.alias or name}")
    elif isinstance(value, list):
        for i, item in enumerate(value):
            _set_yaml_paths(item, f"{where}[{i}]")


def _check_unique(items: Iterable[YAMLObject], key_name: str) -> None:
    visited: set[object] = set()
    for item in items:
        key = getattr(item, key_name)
        if key is None:
            continue
        if key in visited:
            raise RocketCANError(
                f"{item.yaml_path}.{key_name}",
                f"duplicate {key_name} {key!r}",
            )
        visited.add(key)


def _lookup_reference[T](
    name: str | None,
    lookup: Callable[[str], T],
    *,
    where: str,
    unknown_message: str,
    missing_message: str = "reference is required",
) -> T:
    if name is None:
        raise RocketCANError(where, missing_message)
    try:
        return lookup(name)
    except KeyError:
        raise RocketCANError(where, unknown_message) from None


def _validate_field(field: Field, data: RocketCAN, *, metadata: bool = False) -> None:
    where = field.yaml_path
    if field.bytes is None and not metadata:
        raise RocketCANError(f"{where}.bytes", "field requires a byte width")
    if field.bytes is not None and field.bytes <= 0:
        raise RocketCANError(f"{where}.bytes", "byte width must be positive")

    if field.type == "enum":
        _lookup_reference(
            field.enum,
            data.get_enum,
            where=f"{where}.enum",
            missing_message="enum field requires an enum name",
            unknown_message=f"cannot find enum named {field.enum!r}",
        )
    elif field.type == "bitfield":
        _lookup_reference(
            field.bitfield,
            data.get_bitfield,
            where=f"{where}.bitfield",
            missing_message="bitfield field requires a bitfield name",
            unknown_message=f"cannot find bitfield named {field.bitfield!r}",
        )


def _validate_rocketcan(data: RocketCAN) -> None:
    """verify the validity of the decoded RocketCAN object"""
    _check_unique(data.enums, "name")
    _check_unique(data.bitfields, "name")
    _check_unique(data.message_fields, "id")
    _check_unique(data.messages, "name")
    _check_unique(data.messages, "id")

    if not data.sid.fields:
        raise RocketCANError(
            f"{data.sid.yaml_path}.fields", "at least one SID field is required"
        )

    _check_unique(data.sid.fields, "index")
    for field in data.sid.fields:
        if field.index <= 0:
            raise RocketCANError(f"{field.yaml_path}.index", "index must be positive")
        if field.type == "enum":
            _lookup_reference(
                field.enum,
                data.get_enum,
                where=f"{field.yaml_path}.enum",
                missing_message="enum field requires an enum name",
                unknown_message=f"cannot find enum named {field.enum!r}",
            )

    for field in data.message_fields:
        _validate_field(field, data)
    for message in data.messages:
        _check_unique(message.fields, "index")
        for field in message.fields:
            if field.index is None or field.index <= 0:
                raise RocketCANError(
                    f"{field.yaml_path}.index", "index must be positive"
                )
            if isinstance(field, RefField):
                _lookup_reference(
                    field.ref,
                    data.get_message_field,
                    where=f"{field.yaml_path}.ref",
                    unknown_message=f"cannot find message field {field.ref!r}",
                )
            else:
                _validate_field(field, data)
        if message.metadata is not None:
            _validate_field(message.metadata, data, metadata=True)
