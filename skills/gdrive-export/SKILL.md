---
name: gdrive-export
description: Use when the user asks to export, download or convert an existing Google Doc to markdown or an existing Google Sheet (spreadsheet) to CSV from the terminal, given a docs.google.com / drive.google.com URL or a file ID, using the gdrive-export CLI.
---

# gdrive-export

`gdrive-export` exports Google Docs as markdown and Google Sheets as CSV. It
only reads from Google (read-only scopes) and writes local files.

## Commands

```sh
gdrive-export export [flags] <file ID or URL>...
gdrive-export login --credentials <client JSON>   # or --client-id/--client-secret
```

Global flags to authenticate as a GCP service account instead of the login
token (no browser; each can also be set in the configuration file as
`service_account_key`, `application_default_credentials`, `subject`):

- `--service-account-key <path>`: JSON key of a service account.
- `--application-default-credentials`: Application Default Credentials.
- `--subject <email>`: Google Workspace user to impersonate via domain-wide
  delegation; without it the service account sees only files shared with its
  own email address.

`export` flags:

- `-o, --output-dir <dir>`: directory to write to (default `.`). It must
  already exist. `-` writes to standard output.
- `--sheet <name>`: export only this worksheet of each Google Sheet (default:
  all worksheets).

Arguments may be bare file IDs or URLs such as
`https://docs.google.com/document/d/<id>/edit`,
`https://docs.google.com/spreadsheets/d/<id>/edit#gid=0` or
`https://drive.google.com/file/d/<id>/view`.

## Output

- Google Doc: `<title>.md` (Drive's native markdown export; all tabs in one
  file; images as base64 data URIs, so files can be large).
- Google Sheet: one `<title>_<worksheet>.csv` per worksheet, with formatted
  values (as shown in the UI), not formulas.
- Spaces in names become `_`; characters such as `/ : * ? " < > |` are
  removed.
- Progress lines (`exported <path>`) and errors go to standard error.

## Behaviour to rely on

- Existing files are **never overwritten**: the output fails with
  `file exists: <path>`. To re-export, ask the user before deleting the old
  file, or export to another directory.
- One failing input does not stop the others; the exit code is 1 if any
  failed. Read standard error for `error: <input>: ...` lines.
- `-o -` accepts one input only; for a Google Sheet with several worksheets
  it needs `--sheet`.
- Only Google Docs and Google Sheets are supported (`unsupported type ...`
  otherwise). Files on shared drives work.

## Errors

- `please run command login first` or `invalid token. please login again`:
  ask the user to run `gdrive-export login` (it opens a browser for consent),
  e.g. by typing `! gdrive-export login` in the prompt. Do not run it
  without asking.
- HTTP 404 or 403 from Google: the account has no access to the file, or the
  ID is wrong. With a service account, the file must be shared with the
  service account's email, or `--subject` must name a user who can open it.
- `unauthorized_client` with `--subject`: domain-wide delegation is not
  granted for the service account's client ID and the scopes `drive.readonly`
  and `spreadsheets.readonly` in the Google Workspace admin console.

## Read-only / plan mode

`export` writes local files and `login` writes tokens to the configuration;
do not run either in plan or read-only mode.
