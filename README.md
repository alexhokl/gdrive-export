# gdrive-export

A CLI to export existing Google Docs as markdown and existing Google Sheets as
CSV.

- A Google Doc is exported to `<title>.md` with Google Drive's native markdown
  export (all tabs in one file; images are embedded as data URIs).
- Each worksheet of a Google Sheet is exported to `<title>_<worksheet>.csv`
  with the values as shown in the Google Sheets UI.
- Spaces in file names are replaced with `_`.
- Existing files are never overwritten.

## Installation

```sh
go install github.com/alexhokl/gdrive-export@latest
```

## Setup

1. In [Google Cloud Console](https://console.cloud.google.com/), create or
   pick a project and enable the **Google Drive API** and the **Google Sheets
   API**.
2. Configure the OAuth consent screen. While the app is in testing, add your
   Google account as a test user.
3. In [Credentials](https://console.cloud.google.com/apis/credentials), create
   an **OAuth client ID** of type **Desktop app** and download its JSON file.
4. Log in. The browser opens for consent and the tokens are saved to the
   configuration file:

   ```sh
   gdrive-export login --credentials ~/Downloads/client_secret.json
   ```

   Alternatively, pass `--client-id` and `--client-secret`. Later logins
   reuse the saved client ID and secret.

The scopes requested are read-only: `drive.readonly` and
`spreadsheets.readonly`.

### Service account

To export without a browser (e.g. from a scheduled job), authenticate as a GCP
service account instead of logging in. Enable the Google Drive API and the
Google Sheets API in the service account's project, then pass one of these
flags (or set the matching key in the configuration file):

| Flag | Configuration key | Description |
|------|-------------------|-------------|
| `--service-account-key <path>` | `service_account_key` | JSON key of the service account |
| `--application-default-credentials` | `application_default_credentials` | Application Default Credentials (`GOOGLE_APPLICATION_CREDENTIALS`, `gcloud auth application-default login`, or the service account of GKE Workload Identity, Cloud Run or GCE) |
| `--subject <email>` | `subject` | Google Workspace user to impersonate via domain-wide delegation (optional) |

```sh
gdrive-export export --service-account-key ~/keys/exporter.json <file id>
```

Without `--subject`, a service account can read only files shared with its
own email address. These options take precedence over the login token;
`--service-account-key` and `--application-default-credentials` cannot be used
together.

## Configuration

The configuration (OAuth client and tokens) is stored at
`<user config directory>/gdrive-export/config.yaml`, which is
`~/Library/Application Support/gdrive-export/config.yaml` on macOS and
`~/.config/gdrive-export/config.yaml` on Linux. Use `--config` to point to
another file.

## Examples

```sh
# export a Google Doc to the current directory
gdrive-export export https://docs.google.com/document/d/<id>/edit

# export a Google Doc and every worksheet of a Google Sheet to a directory
gdrive-export export -o ~/Desktop/exports <doc id> https://docs.google.com/spreadsheets/d/<id>/edit

# export a single worksheet
gdrive-export export --sheet Summary <sheet id>

# print a Google Doc to standard output
gdrive-export export -o - <doc id>
```

Arguments are file IDs or Google Docs, Sheets or Drive URLs. Files on shared
drives are supported. Only Google Docs and Google Sheets can be exported.

If an input fails (not found, no access, unsupported type, output file
already exists), the error is printed, the remaining inputs are still
exported, and the exit code is 1.

`-o -` (standard output) accepts only one input, and for a Google Sheet with
more than one worksheet it requires `--sheet`.

## Agent skill

`skills/gdrive-export/SKILL.md` describes the CLI for AI coding agents.
Install it with `task install-skill`.

## Development

```sh
task build
task test
```

To develop against a local checkout of
[helper](https://github.com/alexhokl/helper), uncomment the `replace` line in
`go.mod`, and comment it out again before committing.

## License

[MIT](LICENSE)
