---
name: blindfold
description: "Lists, sets, copies and removes the keys of a .env file without ever showing a value. Use when asked whether a .env or another secrets file is there, complete or filled in, or to add, change, rotate, copy or remove a secret in it."
---

Never open a `.env` with `cat`, `grep`, `sed` or an editor. What you read ends up in the record of the conversation.

- `blindfold read <path>` says which keys have a value, which have none, and which `<path>.template` has and the file has not.
- `<command> | blindfold set <path> <KEY>` adds a key. Add `--overwrite` only when you mean to replace its value.
- `blindfold copy <from> <to> <KEY>` writes a key from one file into another. Never pipe it out of the first one.
- `blindfold remove <path> <KEY>` deletes a key.

Never write a secret into a command, and never ask for one in the chat. For a value that only the user has, open a dialog and pipe it in:

`zenity --password --title="<what it is>" | blindfold set <path> <KEY>`

A refusal leaves the file as it was. When it asks for a person to fix the file, hand it over: fixing it means reading it.
