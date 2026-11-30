# Advent of Code Solutions

Personal solutions organized as `YEAR/dayNN/`. Solutions should remain runnable with their language's own toolchain without the AoC CLI.

## Setup

For local development, clone or extract `advent-of-code-environment` next to this directory and run:

```sh
make setup-local
```

Once the environment has been published and tagged, use `make setup` to install the declared CLI version into `~/.local/bin`. This pins the installation, not every subsequent invocation of the global command; another installation can replace it. Both setup paths need Go and Make.

See the environment README for personal configuration and authentication. `aoc.json` marks this directory as a workspace; no credentials belong here.

```sh
aoc root
aoc init 1 --year 2026
aoc start 1 --year 2026
```

`start` requires an unlocked puzzle and either cached input or configured credentials. Input files and copied examples are ignored by Git. Do not commit puzzle text or private data. Select a solution language independently of the Go CLI.
