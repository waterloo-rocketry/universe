import argparse
import importlib
import pkgutil
import sys
from pathlib import Path

from gen_parsley.errors import ValidationError
from gen_parsley.parse import load_rocketcan


def file_path(val):
    path = Path(val)
    if not path.is_file():
        raise argparse.ArgumentTypeError(f"'{path}' is not a valid file.")
    return path


def folder_path(val):
    path = Path(val)
    if not path.is_dir():
        raise argparse.ArgumentTypeError(f"'{path}' is not a valid directory.")
    return path


def available_targets() -> list[str]:
    gen_parsley_root = Path(__file__).resolve().parent
    return sorted(
        m.name.removeprefix("gen_")
        for m in pkgutil.iter_modules([str(gen_parsley_root)])
        if m.name.startswith("gen_")
    )


def main():
    parser = argparse.ArgumentParser(
        prog="Generative Parsley",
        description="Generate Parsley configs from RocketCAN!",
    )

    targets = available_targets()
    parser.add_argument("path", type=file_path, help="Path to rocketcan.yaml schema")
    parser.add_argument(
        "-t",
        "--target",
        choices=targets,
        required=True,
        help="Target language to generate Parsley configs to",
    )
    parser.add_argument(
        "-o",
        "--out",
        type=folder_path,
        help="Output folder for generated files",
    )
    parser.add_argument(
        "--validate",
        action="store_true",
        help=(
            "After generating, type-check the output in a temporary copy of parsley-ts. "
            "Requires Node.js on PATH and a writable parsley-ts project with its npm dependencies "
            "installed. Set GEN_PARSLEY_TS_PROJECT to use a different checkout. "
            "Generated files are left in place if validation fails."
        ),
    )

    args = parser.parse_args()

    data = load_rocketcan(args.path)

    out_dir = args.out
    if out_dir is None:
        out_dir = Path(__file__).resolve().parent.parent.parent / "out" / args.target

    gen_target = importlib.import_module(f".gen_{args.target}", package=__package__)
    generator = gen_target.Generator(out_dir)
    generator.generate(data)

    if args.validate:
        try:
            ts_version = generator.validate()
        except ValidationError as exc:
            print(exc, file=sys.stderr)
            sys.exit(1)
        if ts_version:
            print(f"type-check passed (TypeScript {ts_version})")
        else:
            print("TypeScript type-check passed")

    print(f"configs written to {out_dir}")


if __name__ == "__main__":
    main()
