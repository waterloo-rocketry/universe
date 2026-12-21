import re
from functools import cached_property
from typing import Annotated, Any, Literal

from pydantic import (
    BaseModel,
    BeforeValidator,
    ConfigDict,
    Discriminator,
    PrivateAttr,
    Strict,
    Tag,
    model_validator,
)

_INT_PATTERN = re.compile(r"-?(0|[1-9][0-9]*|0[xX][0-9a-fA-F]+)")


def _parse_int(value: Any) -> Any:
    """strictyaml gives ints as strings: accept decimal or 0x hex, nothing else"""
    if isinstance(value, str):
        if not _INT_PATTERN.fullmatch(value):
            raise ValueError(f"invalid integer {value!r}")
        return int(value, 0)
    return value


Int = Annotated[int, BeforeValidator(_parse_int), Strict()]


class YAMLObject(BaseModel):
    """base class for all yaml-derived models, with path info"""

    model_config = ConfigDict(
        frozen=True,
        extra="forbid",
        alias_generator=lambda name: name.replace("_", "-"),
        validate_by_name=True,
        validate_by_alias=True,
    )

    _yaml_path: str | None = PrivateAttr(default=None)

    @property
    def yaml_path(self) -> str | None:
        """where this object is in the yaml, e.g. root.messages[7].fields[2]; set by the parser"""
        return self._yaml_path

    @model_validator(mode="before")
    @classmethod
    def _null_to_none(cls, data: Any) -> Any:
        # strictyaml reads `null` as the string "null"
        if isinstance(data, dict):
            return {key: None if value == "null" else value for key, value in data.items()}
        return data

    def __eq__(self, other: object) -> bool:
        # yaml_path is where an object came from, not part of what it is
        if type(other) is not type(self):
            return NotImplemented
        return all(getattr(self, name) == getattr(other, name) for name in type(self).model_fields)


class ConfigItem(YAMLObject):
    name: str
    desc: str = ""


class SIDField(ConfigItem):
    index: Int
    bits: Int
    type: Literal["enum", "message_type", "metadata"]
    enum: str | None = None


class SID(YAMLObject):
    fields: list[SIDField] = []

    def get_field(self, name: str) -> SIDField:
        matches = [item for item in self.fields if item.name == name]
        if len(matches) != 1:
            raise KeyError(name)
        return matches[0]


class Field(ConfigItem):
    id: str | None = None
    index: Int | None = None
    bytes: Int | None = None
    type: Literal["ascii", "bitfield", "enum", "int", "uint", "raw"]
    unit: str | None = None
    bitfield: str | None = None
    enum: str | None = None


class RefField(YAMLObject):
    ref: str
    index: Int


def _field_or_ref(value: Any) -> str:
    is_ref = isinstance(value, RefField) or (isinstance(value, dict) and "ref" in value)
    return "RefField" if is_ref else "Field"


# a message field is either inline or a `ref` to a shared one. pydantic puts
# the tag in error locations, so the parser drops UNION_TAGS from paths
UNION_TAGS = ("Field", "RefField")
FieldOrRef = Annotated[
    Annotated[Field, Tag("Field")] | Annotated[RefField, Tag("RefField")],
    Discriminator(_field_or_ref),
]


class Message(ConfigItem):
    id: Int
    metadata: Field | None = None
    fields: list[FieldOrRef] = []


class EnumValue(ConfigItem):
    value: Int
    doc_link: str | None = None


class Enum(ConfigItem):
    prefix: str
    members: list[EnumValue]


class BitfieldBit(ConfigItem):
    bit: Int


class Bitfield(ConfigItem):
    prefix: str
    bits: list[BitfieldBit]


class RocketCAN(YAMLObject):
    sid: SID
    message_fields: list[Field]
    messages: list[Message]
    enums: list[Enum]
    bitfields: list[Bitfield]

    @cached_property
    def _bitfields_by_name(self) -> dict[str, Bitfield]:
        return {bitfield.name: bitfield for bitfield in self.bitfields}

    @cached_property
    def _enums_by_name(self) -> dict[str, Enum]:
        return {enum.name: enum for enum in self.enums}

    @cached_property
    def _message_fields_by_id(self) -> dict[str, Field]:
        return {item.id: item for item in self.message_fields if item.id is not None}

    def get_bitfield(self, name: str) -> Bitfield:
        return self._bitfields_by_name[name]

    def get_enum(self, name: str) -> Enum:
        return self._enums_by_name[name]

    def get_message_field(self, ref: str) -> Field:
        return self._message_fields_by_id[ref]
