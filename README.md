<h1 align="center">blindfold</h1>

<p align="center">
  <a href="https://github.com/whaaaley/blindfold/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/blindfold/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/blindfold"><img src="https://pkg.go.dev/badge/github.com/whaaaley/blindfold.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Changes a `.env` file without ever showing a value.**

A coding agent that opens a `.env` file to add one key has read every secret in it, and so has the record of its conversation.
The same goes for a person who shares their screen.

Blindfold lists the keys, says which are filled in, and adds, copies or removes one at a time.
No command prints a value, and none has a flag that would.

```
$ blindfold read .env
Read /home/ada/shop/.env
API_URL=***
API_TOKEN=

missing from .env: STRIPE_KEY

carrying no value: API_TOKEN
```

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.21 or later, run:

```sh
go install github.com/whaaaley/blindfold@latest
blindfold --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

### First run

Make a file with one key, then list it:

```sh
openssl rand -hex 32 | blindfold set .env SESSION_SECRET
blindfold read .env
```

It prints `SESSION_SECRET=***`. The secret went from one program into the file, and nobody saw it.

## Background

An agent is often asked whether a key is set, or to add one. Neither needs the values, but `cat`, `grep` and an editor show them all.
What an agent reads goes to a model's provider and into a log, so a secret it has seen is one to replace.

Blindfold works on your secrets without anyone seeing them.

## Usage

`blindfold help` prints this page, and `blindfold --help` prints the same.

```
NAME
    blindfold - changes a .env file without ever showing a value

SYNOPSIS
    blindfold read <path>
    blindfold set <path> <KEY> [--overwrite] [--empty]
    blindfold remove <path> <KEY>
    blindfold copy <from> <to> <KEY> [--overwrite]
    blindfold --version
    blindfold help

DESCRIPTION
    read lists the keys as KEY=*** with a value and KEY= without one,
    then the keys that <path>.template has and the file has not. A
    path alone does the same.

    set adds a key. It takes the value from standard input, or from a
    hidden prompt at a terminal, and never as an argument. The file
    is made when there is none.

    remove deletes a key and every line of its value.

    copy writes a key's value from one file into another.

    A file is read as the --env-file of Deno and Node.js reads it.
    Only the lines of the one key change.

OPTIONS
    --overwrite
        Let set or copy replace a key that is there already.

    --empty
        Let set write the key with no value.

    --version, -v
        Print the version blindfold was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help, -h
        Print this page.

EXIT STATUS
    0    done
    1    refused or failed, for the reason on stderr
```

## What it does

**Lists keys, never values.** `read` shows which keys have a value, which have none, and which the template asks for.

**Takes a value unseen.** `set` reads it from another program or a hidden prompt. For a value that only a person has, an agent can open a dialog:

```sh
zenity --password --title="Stripe key" | blindfold set .env STRIPE_KEY
```

**Copies between files.** `copy` moves a secret that two projects share, without a stop on the way.

**Changes one key alone.** Comments, order and line endings stay. The new text is read again before it is written, and when another key would change, nothing is written.

**Reads as your program does.** It follows the `--env-file` of Deno and Node.js, down to its odd corners.

[The reference](docs/reference.md) lists each command, each refusal and how a value is written.

## Performance

Blindfold reads and writes one small file, so it is done before you notice.

## Compared with others

```
                              Blindfold        An editor        A secrets manager
Shows the values              never            all of them      when asked
Keeps your .env as it is      yes              yes              often replaces it
Says which keys are missing   yes              no               some do
Encrypts the file             no               no               yes
Needs an account              no               no               often
```

Choose [SOPS](https://getsops.io/) to keep secrets encrypted in a repository.

### No advertisements

Your terminal is no billboard. Blindfold prints what you asked for and nothing about anything else, and it always will.

That shouldn't need saying. But from July 2025 to September 2026, [dotenv](https://github.com/motdotla/dotenv/blob/master/CHANGELOG.md) 17 printed lines like this one into other people's programs as they started:

```
encrypt with dotenvx: https://dotenvx.com
```

They were called tips, and were on unless you turned them off. Version 18 took them out.

## Project structure

```
main.go             entry point
src/
  cli/              the command, its usage page and its exit codes
  envfile/          reads a .env as Deno and Node.js do, and changes one key
  prompt/           the hidden prompt at a terminal
docs/
  reference.md      the commands, the refusals, and how a file is read and written
SKILL.md            rules for coding agents that handle a .env
AGENTS.md           links to this README, for coding agents
CLAUDE.md           links to this README, for Claude Code
.canon/             blindfold's rules, checked by canon
.canon-shared/      the canon rules shared word for word with the sibling projects
.hooks/             the maintainer's Git hooks
.parity/            which files blindfold keeps in step with its sibling projects
countersign.toml    the checks and hooks only the maintainer may approve changes to
.gitattributes      checks every text file out with LF line endings, on every platform
scripts/
  check             runs the lint, test and rule checks
.github/workflows/  the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, the file names, and go vet for Linux, macOS and Windows
scripts/check test       # go test ./...
scripts/check cov        # the tests, with how much of the code they run
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and [canon](https://github.com/whaaaley/canon) holds the code to its rules. Only canon has to be installed, since the script fetches dogtag itself.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases blindfold with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Blindfold is written in Go. Files that end in `_edge.go` reach outside the program, and no other does. `gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Showing a value.** One flag for it would make every other command unsafe to trust.
- **A value as an argument.** It would stand in the shell's history and in the list of programs.
- **Encryption.** Blindfold guards what is shown, and the file stays as readable as it was.

## Common issues

### A key is missing from the list

**Why:** Its line isn't a plain `KEY=value`, or it belongs to a value that began above, such as an open quote.

**Fix:** Write it as `KEY=value` in an editor, in capitals and without spaces around the equals sign.

### No value arrived

```
blindfold: no value arrived
```

**Why:** The program before the pipe printed nothing, or there was no pipe.

**Fix:** Run that program alone to see why. To write a key without a value, add `--empty`.

## License

Blindfold is released under the [MIT license](LICENSE).
