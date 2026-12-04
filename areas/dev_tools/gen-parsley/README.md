# gen-parsley

A code generator that reads a `rocketcan.yaml` CAN message definition and produces TypeScript.

## Setup

Install [uv](https://docs.astral.sh/uv/getting-started/installation/), then run from the repository root:

```bash
uv sync --project areas/dev_tools/gen-parsley
```

## Running

From the repository root, provide the path to the RocketCAN YAML file:

```bash
uv run --project areas/dev_tools/gen-parsley gen-parsley path/to/rocketcan.yaml --target ts
```

By default, files are written to `areas/dev_tools/gen-parsley/out/ts`. To use another existing directory, pass `--out path/to/output`.

## Validating generated code

### TypeScript

Complete the Python setup above and make sure both validation prerequisites are available.

- **Node.js on `PATH`.** Run `node --version` in the same shell you use to run `gen-parsley`.
- **A writable `parsley-ts` checkout with its npm dependencies installed.** Validation uses the project's source files, `tsconfig.json`, and local TypeScript compiler.

Validation was tested with Node.js 24 and TypeScript 5.9.3. Regular generation without `--validate` requires only the Python setup.

#### Use the repository's parsley-ts project

Run this command from the repository root to install the parsley-ts dependencies, including its TypeScript dev dependency.

```bash
npm --prefix areas/sw_libs/parsley-ts ci --include=dev
```

When running from the source tree, `gen-parsley` uses `areas/sw_libs/parsley-ts` by default.

#### Use another parsley-ts checkout

For a standalone install of `gen-parsley` or a different checkout, set `GEN_PARSLEY_TS_PROJECT` to the root of a `parsley-ts` project with `src`, `package.json`, `tsconfig.json`, and installed dependencies. This setting takes precedence over the repository's project.

Set the variable in PowerShell.

```bash
$env:GEN_PARSLEY_TS_PROJECT = 'C:\path\to\parsley-ts'
```

In Bash, export the variable.

```bash
export GEN_PARSLEY_TS_PROJECT=/path/to/parsley-ts
```

#### Run validation

Run this command from the repository root.

```bash
uv run --project areas/dev_tools/gen-parsley gen-parsley path/to/rocketcan.yaml --target ts --validate
```

The CLI writes `messageTypes.ts` and `messageDefs.ts`, copies them into a temporary copy of `parsley-ts`, and runs `tsc --noEmit`. The compiler checks syntax, resolves imports, and checks types against the project. If validation fails, the CLI prints the compiler diagnostics, exits with a nonzero status, and leaves the generated files in place.

## Testing

Run the generator's default pytest suite from the repository root. It collects only the unit tests.

```bash
uv run --directory areas/dev_tools/gen-parsley pytest
```

To opt in to the integration checks, install Node.js and the parsley-ts dev dependencies, then target `tests/integration/` explicitly and pass a RocketCAN YAML file with `--rocketcan`. Relative YAML paths are resolved from the shell's working directory. This example uses a `rocketcan` checkout next to `universe`.

```bash
npm --prefix areas/sw_libs/parsley-ts ci --include=dev
uv run --project areas/dev_tools/gen-parsley pytest areas/dev_tools/gen-parsley/tests/integration --rocketcan ../rocketcan/rocketcan.yaml
```

The integration checks type-check freshly generated definitions, verify that a deliberate type error is reported, and run the parsley-ts test suite against the generated definitions. They use temporary copies of parsley-ts, so the checked-in definitions stay untouched.
