package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/alexhokl/gdrive-export/helper"
	"github.com/alexhokl/helper/googleapi"
	"github.com/spf13/cobra"
	drive "google.golang.org/api/drive/v3"
	sheets "google.golang.org/api/sheets/v4"
)

type exportOptions struct {
	outputDir string
	sheet     string
}

var exportOpts exportOptions

// exportCmd represents the export command
var exportCmd = &cobra.Command{
	Use:   "export <file ID or URL>...",
	Short: "Export Google Docs as markdown and Google Sheets as CSV",
	Long: `Export Google Docs as markdown and Google Sheets as CSV.

Each argument is a file ID or a Google Docs, Sheets or Drive URL.
A Google Doc is exported to <title>.md; each worksheet of a Google Sheet is
exported to <title>_<worksheet>.csv. Spaces in names are replaced with "_".

Existing files are never overwritten. A failed input is reported and the
remaining inputs are still exported; the exit code is 1 if any input failed.`,
	Example: `  gdrive-export export https://docs.google.com/document/d/<id>/edit
  gdrive-export export -o ~/Desktop <doc id> <sheet id>
  gdrive-export export --sheet Summary -o - https://docs.google.com/spreadsheets/d/<id>/edit`,
	Args:    validateExportArgs,
	PreRunE: validateExportOptions,
	RunE:    runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)

	flags := exportCmd.Flags()
	flags.StringVarP(&exportOpts.outputDir, "output-dir", "o", ".", `Directory to write files to ("-" writes a single output to standard output)`)
	flags.StringVar(&exportOpts.sheet, "sheet", "", "Name of the only worksheet to export from Google Sheets (default: all worksheets)")
}

// validateExportArgs requires at least one file ID or URL, and points out
// when the value given to --output-dir looks like the file that was meant to
// be exported.
func validateExportArgs(_ *cobra.Command, args []string) error {
	if len(args) > 0 {
		return nil
	}
	msg := "missing argument <file ID or URL>: specify at least one Google Doc or Google Sheet to export"
	if exportOpts.outputDir != helper.StdoutOutputDir && helper.LooksLikeFileReference(exportOpts.outputDir) {
		msg += fmt.Sprintf(
			"\n[%s] was taken as the value of --output-dir (-o); put the output directory after -o and the file after it, e.g. gdrive-export export -o . %s",
			exportOpts.outputDir,
			exportOpts.outputDir,
		)
	}
	return errors.New(msg)
}

func validateExportOptions(_ *cobra.Command, args []string) error {
	if exportOpts.outputDir == helper.StdoutOutputDir {
		if len(args) > 1 {
			return errors.New(`output to standard output ("-o -") supports only one file`)
		}
		return nil
	}
	info, err := os.Stat(exportOpts.outputDir)
	if err != nil {
		return fmt.Errorf("output directory [%s] is not accessible: %w", exportOpts.outputDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output directory [%s] is not a directory", exportOpts.outputDir)
	}
	return nil
}

type exporter struct {
	drive  *drive.Service
	sheets *sheets.Service
	stdout io.Writer
	stderr io.Writer
}

func runExport(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	httpClient, err := newHTTPClient(ctx)
	if err != nil {
		return err
	}
	driveService, err := googleapi.NewDriveService(ctx, httpClient)
	if err != nil {
		return fmt.Errorf("unable to create Google Drive service: %w", err)
	}
	sheetsService, err := googleapi.NewSpreadsheetService(ctx, httpClient)
	if err != nil {
		return fmt.Errorf("unable to create Google Sheets service: %w", err)
	}

	e := &exporter{
		drive:  driveService,
		sheets: sheetsService,
		stdout: cmd.OutOrStdout(),
		stderr: cmd.ErrOrStderr(),
	}

	failed := 0
	for _, input := range args {
		if err := e.export(input); err != nil {
			failed++
			_, _ = fmt.Fprintf(e.stderr, "error: %s: %v\n", input, err)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d inputs failed", failed, len(args))
	}
	return nil
}

// newHTTPClient returns an HTTP client authenticated with a service account
// key, Application Default Credentials, or the token saved by login.
func newHTTPClient(ctx context.Context) (*http.Client, error) {
	auth, err := helper.GetAuthSettings()
	if err != nil {
		return nil, err
	}

	scopes := readOnlyScopes
	var opts []googleapi.ServiceAccountOption
	if auth.Subject != "" {
		opts = append(opts, googleapi.WithSubject(auth.Subject))
	}

	switch auth.Method {
	case helper.AuthServiceAccountKey:
		return googleapi.NewServiceAccountHttpClient(ctx, auth.ServiceAccountKey, scopes, opts...)
	case helper.AuthApplicationDefault:
		return googleapi.NewDefaultHttpClient(ctx, scopes, opts...)
	default:
		token, config, err := helper.GetConfiguration()
		if err != nil {
			return nil, err
		}
		return config.Client(ctx, token), nil
	}
}

func (e *exporter) export(input string) error {
	fileID, err := helper.ParseFileID(input)
	if err != nil {
		return err
	}
	file, err := googleapi.GetFileMetadata(e.drive, fileID)
	if err != nil {
		return err
	}

	switch file.MimeType {
	case googleapi.MimeTypeGoogleDocument:
		return e.exportDocument(file)
	case googleapi.MimeTypeGoogleSpreadsheet:
		return e.exportSpreadsheet(file)
	default:
		return fmt.Errorf("unsupported type %s", file.MimeType)
	}
}

func (e *exporter) exportDocument(file *drive.File) error {
	body, err := googleapi.ExportFile(e.drive, file.Id, googleapi.MimeTypeMarkdown)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()

	fileName := helper.SanitizeFileName(file.Name) + ".md"
	path, err := helper.WriteOutput(exportOpts.outputDir, fileName, e.stdout, func(w io.Writer) error {
		_, err := io.Copy(w, body)
		return err
	})
	if err != nil {
		return err
	}
	e.reportExported(path)
	return nil
}

func (e *exporter) exportSpreadsheet(file *drive.File) error {
	titles, err := e.sheetTitles(file)
	if err != nil {
		return err
	}

	var errs []error
	for _, title := range titles {
		if err := e.exportSheet(file, title); err != nil {
			errs = append(errs, fmt.Errorf("worksheet %s: %w", title, err))
		}
	}
	return errors.Join(errs...)
}

// sheetTitles returns the worksheets to export: the one named by --sheet, or
// else all worksheets.
func (e *exporter) sheetTitles(file *drive.File) ([]string, error) {
	titles, err := googleapi.GetSheetTitles(e.sheets, file.Id)
	if err != nil {
		return nil, err
	}

	if exportOpts.sheet != "" {
		for _, title := range titles {
			if title == exportOpts.sheet {
				return []string{title}, nil
			}
		}
		return nil, fmt.Errorf("worksheet %s not found", exportOpts.sheet)
	}

	if exportOpts.outputDir == helper.StdoutOutputDir && len(titles) > 1 {
		return nil, fmt.Errorf(`spreadsheet has %d worksheets; use --sheet to pick one for output to standard output`, len(titles))
	}
	return titles, nil
}

func (e *exporter) exportSheet(file *drive.File, title string) error {
	rows, err := googleapi.GetSheetValues(e.sheets, file.Id, title)
	if err != nil {
		return err
	}

	fileName := helper.SanitizeFileName(file.Name+"_"+title) + ".csv"
	path, err := helper.WriteOutput(exportOpts.outputDir, fileName, e.stdout, func(w io.Writer) error {
		return helper.WriteCSV(w, rows)
	})
	if err != nil {
		return err
	}
	e.reportExported(path)
	return nil
}

func (e *exporter) reportExported(path string) {
	if path == helper.StdoutOutputDir {
		return
	}
	_, _ = fmt.Fprintf(e.stderr, "exported %s\n", path)
}
