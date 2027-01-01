# Reference

Every command of blindfold, what it prints, and how it reads and writes a `.env` file.

## Commands

| Command | What it does |
| --- | --- |
| `blindfold read <path>` | lists the keys, with every value hidden |
| `blindfold <path>` | the same as `read` |
| `blindfold set <path> <KEY>` | adds a key, and creates the file when there is none |
| `blindfold remove <path> <KEY>` | deletes a key and every line of its value |
| `blindfold copy <from> <to> <KEY>` | writes a key's value from one file into another |

A key is an uppercase letter, then uppercase letters, digits or underscores, such as `STRIPE_KEY`.

| Flag | With | What it does |
| --- | --- | --- |
| `--overwrite` | `set`, `copy` | replaces a key that is there already |
| `--empty` | `set` | writes the key with no value, and nothing else |

A flag stands anywhere after `blindfold`. Everything after `--` is a path or a key, so a path may begin with a dash.

## What read prints

```
API_URL=***
API_TOKEN=

missing from .env: STRIPE_KEY

carrying no value: API_TOKEN
```

`***` stands for a value and nothing for none. The list goes to standard output, and `Read <path>` to standard error.

`missing from` names the keys that the template has and the file has not. The template is the file's own path with `.template` behind it. Without one, that line is left out.

A value that names a variable the file doesn't define, such as `$HOME`, counts as a value, since the environment may fill it.

## Where set takes the value from

From standard input, without its last line break:

```sh
pass show stripe | blindfold set .env STRIPE_KEY
```

At a terminal it asks instead, and shows nothing of what is typed. Enter ends it, and Ctrl-C or Ctrl-D cancels. The prompt takes one line, so a value of several lines has to be piped in.

There is no way to give the value as an argument. It would stand in the shell's history and in the list of running programs.

An empty value needs `--empty`. A shell often gives a program an empty input, and that would clear a secret by mistake.

## How a file is read

Blindfold reads a file as Deno's `--env-file` does, which follows Node.js. Some of it surprises:

- A backslash doesn't escape a quote: `A="one \"` ends on its own line.
- A quoted value runs to its closing quote, over as many lines as it needs.
- A value of only spaces goes on into the next line, so `A= ` before `B=1` gives `A` the value `B=1`.
- `$NAME` and `${NAME}` are filled in without quotes and in double quotes, from the keys above.
- When a key stands there twice, the first one counts.

## How a file is written

Only the lines of the one key change. Comments, order, blank lines and line endings stay as they are. A new key goes to the end.

A value is written bare when it holds only letters, digits and `_ . / : @ % + , = ~ ^ -`. Any other goes into single quotes, or into double quotes when it holds a single quote or a line break.

Before anything is written, the new text is read again and compared with the old one. If any other key would change, nothing is written.

The new text goes into a file beside the old one, which then takes its place, so nobody sees half a file. The file keeps its permissions, and a link still points to it. A new file can be read by its owner alone.

## What it refuses

Each refusal says why and what to do, on standard error, and leaves the file as it was:

```
blindfold: STRIPE_KEY is already in /home/ada/shop/.env
next: pass --overwrite to replace its value
```

- A file with a quote that never closes, with a NUL, or with an equals sign that has neither key nor value.
- A file that isn't UTF-8, and an edit of one that begins with a byte order mark.
- An edit of a key that stands there twice, or as `export KEY=` or `KEY = value`.
- A `copy` of a key that has no value, or whose value names a variable the file doesn't define.
- A value that couldn't be read back exactly, such as one with a carriage return.

No refusal ever shows a value or a part of one.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | done |
| 1 | refused or failed, for the reason on standard error |
