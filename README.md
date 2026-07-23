# envdiff

`envdiff` compares two captured environment files and reports keys that were added, removed, or changed. It is useful when comparing SSH session captures, deployment targets, or bastion host profiles without loading either file into a shell.

## Quick start

```sh
go install github.com/adim-ibr/envdiff@latest
envdiff --left before.env --right after.env
```

Sample `before.env`:

```sh
# captured from bastion-a
export SSH_AUTH_SOCK=/tmp/ssh-agent.sock
export LANG=en_US.UTF-8
export EDITOR=vim
```

Sample `after.env`:

```sh
export SSH_AUTH_SOCK=/tmp/ssh-agent.sock
export LANG=C.UTF-8
export PAGER=less
```

Output:

```text
- EDITOR
+ PAGER
~ LANG: en_US.UTF-8 -> C.UTF-8
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--left` | required | Path to the left environment file. |
| `--right` | required | Path to the right environment file. |
| `--format` | `text` | Output format: `text` or `json`. |
| `--show-same` | `false` | Include identical keys in the output. |

## Input format

- One `KEY=value` assignment per line.
- Blank lines and lines beginning with `#` are ignored.
- An optional `export ` prefix is accepted.
- Single or double quotes around a value are removed.
- Later assignments overwrite earlier assignments for the same key.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No differences were found. |
| `1` | Differences were found. |
| `2` | Invalid flags, unreadable input, or malformed input. |

## Tests

```sh
go test ./...
```
