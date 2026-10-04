# keyscope

Account authority auditor. Read-only: it never signs or sends.

## Usage

    keyscope -chain evm -account 0x... -preset single-key-spof

Presets: `single-key-spof`, `no-slack`.

## Exit codes

0 clean, 1 findings, 2 usage error.
