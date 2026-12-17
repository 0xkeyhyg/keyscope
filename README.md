# keyscope

Account authority auditor. Read-only: it resolves an account's authority modules
(owners, multisig keys, thresholds), sums the live weight, and reports the slack.

No private keys, no transactions. EVM Safe, Solana multisig, Cosmos legacy
multisig, Flow account keys.

## Usage

    keyscope -chain evm -account 0x9f... -preset single-key-spof

Presets: `single-key-spof`, `no-slack`. `--no-report` prints findings without the
weight table.

Sample (fixture, evm):

    $ keyscope -chain evm -account 0x9f... 
    safe:0x9f...                 threshold=3 weight=4 keys=4
      one-key-slack              remove one signer and the threshold still holds
    exit 1

## Verdicts

| verdict | meaning |
| --- | --- |
| `single-key` | one key controls the module |
| `unreachable` | live weight below threshold |
| `exact` | no slack; one lost key bricks it |
| `one-key-slack` | exactly one key can be lost |
| `ok` | two or more keys of slack |

## Exit codes

0 clean, 1 findings, 2 usage error. CI-friendly.

## Status

v0.4, adapters compiled in. Flow adapter added last (keys, weights, revoked set).
