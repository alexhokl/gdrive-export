# AGENTS.md

## Project

`gdrive-export` is a Go (1.26) Cobra/Viper CLI that exports Google Docs as
markdown and Google Sheets as CSV. Google API access goes through
`github.com/alexhokl/helper` (`googleapi`, `authhelper`, `cli`).

## Commands

| Command | Description |
|---------|-------------|
| `task build` | `go build ./...` |
| `task test` | `go test ./...` |
| `task coverage` | tests with coverage |
| `task install` | `go install` |
| `task install-skill` | symlink `skills/gdrive-export` into `~/.agents/skills` and `~/.claude/skills` |

There is no CI.

## Layout

- `main.go` calls `cmd.Execute()`.
- `cmd/root.go`: the `--config` flag, `cli.ConfigureViper` (config at
  `os.UserConfigDir()/gdrive-export/config.yaml`), and `validateToken`
  (`PersistentPreRunE`), which refreshes the saved token before every command
  except `login`, `help` and `completion`, unless a service account is used.
  It also defines the service account flags (`--service-account-key`,
  `--application-default-credentials`, `--subject`), bound to viper keys read
  by `helper.GetAuthSettings`.
- `cmd/login.go`: OAuth browser flow (`googleapi.New` or
  `googleapi.NewFromClientIDSecret`), with read-only scopes `drive.readonly`
  and `spreadsheets.readonly`; tokens and client settings are saved via viper.
- `cmd/export.go`: `newHTTPClient` picks a service account key, Application
  Default Credentials or the saved token; then it resolves each argument to a
  file ID, reads its Drive metadata and exports by MIME type (Docs: Drive
  export as `text/markdown`; Sheets: Sheets API values, one CSV per
  worksheet).
- `helper/`: pure, unit-tested logic (ID/URL parsing, file name sanitising,
  CSV writing, no-overwrite file creation, viper configuration).

## Rules

- Existing files are never overwritten (`helper.WriteNewFile` uses
  `O_EXCL`); do not add a `--force` flag without being asked.
- A failed input must not stop the remaining inputs; the command exits 1 if
  any input failed.
- Drive and Sheets API wrappers belong in `helper/googleapi`, not here.
- To develop against a local `helper` checkout, uncomment
  `// replace github.com/alexhokl/helper => ../helper` in `go.mod`; comment it
  out again before committing.
- Keep logic that can be tested without Google APIs in `helper/` with
  table-driven tests.
