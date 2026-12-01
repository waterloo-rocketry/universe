# gen-parsley

A code generator that reads a `rocketcan.yaml` CAN message definition and produces TypeScript.

## Setup

Install [uv](https://docs.astral.sh/uv/getting-started/installation/), then run from the repository root:

```bash
cd areas/dev_tools/gen-parsley
uv sync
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

```sh
npm --prefix areas/sw_libs/parsley-ts ci --include=dev
```

When running from the source tree, `gen-parsley` uses `areas/sw_libs/parsley-ts` by default.

#### Use another parsley-ts checkout

For a standalone install of `gen-parsley` or a different checkout, set `GEN_PARSLEY_TS_PROJECT` to the root of a `parsley-ts` project with `src`, `package.json`, `tsconfig.json`, and installed dependencies. This setting takes precedence over the repository's project.

Set the variable in PowerShell.

```powershell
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

Run tests from the project directory with `uv run pytest`.

To type-check the full parsley-ts package and run its tests against generated files, install its dependencies, then set `GEN_PARSLEY_ROCKETCAN` to the path of a RocketCAN YAML file before running pytest. For example, in PowerShell:

```powershell
$env:GEN_PARSLEY_ROCKETCAN = 'path/to/rocketcan.yaml'
uv run pytest
```
