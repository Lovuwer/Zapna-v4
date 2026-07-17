package main

import (
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/safefile"
)

var (
	errUploadRecoveryUsage = errors.New("upload recovery command usage is invalid")
	errUploadRecoveryInput = errors.New("upload recovery mounted input is unavailable")
)

type uploadRecoveryCommand struct {
	mode              string
	databaseURLFile   string
	outputRoot        string
	authorizationFile string
	maintenanceEpoch  string
}

type uploadRecoveryExportInputs struct {
	databaseURL   []byte
	authorization []byte
}

func main() {
	os.Exit(runUploadRecovery(os.Args[1:]))
}

func runUploadRecovery(arguments []string) int {
	command, err := parseUploadRecoveryCommand(arguments)
	if err != nil {
		return 2
	}
	inputs, err := loadUploadRecoveryExportInputs(command)
	if err != nil {
		return 1
	}
	defer inputs.clear()

	// ponytail: keep this fail-closed until the package-private
	// exact-version pending adapter and authenticated upload.backup authority
	// are composed together; a partial runtime could create an unauthenticated
	// or non-version-pinned backup.
	return 1
}

func parseUploadRecoveryCommand(arguments []string) (uploadRecoveryCommand, error) {
	if len(arguments) == 0 || arguments[0] != "export" {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	flags := flag.NewFlagSet("upload-recovery export", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	databaseURLFile := flags.String("database-url-file", "", "mounted Postgres credential file")
	outputRoot := flags.String("output", "", "new recovery staging root")
	authorizationFile := flags.String("authorization-file", "", "mounted upload.backup authorization file")
	maintenanceEpoch := flags.String("maintenance-epoch", "", "held source maintenance epoch")
	if flags.Parse(arguments[1:]) != nil || flags.NArg() != 0 {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	for _, path := range []string{*databaseURLFile, *outputRoot, *authorizationFile} {
		if !validUploadRecoveryPath(path) {
			return uploadRecoveryCommand{}, errUploadRecoveryUsage
		}
	}
	epoch, err := uuid.Parse(*maintenanceEpoch)
	if err != nil || epoch == uuid.Nil || epoch.String() != *maintenanceEpoch {
		return uploadRecoveryCommand{}, errUploadRecoveryUsage
	}
	return uploadRecoveryCommand{
		mode:              "export",
		databaseURLFile:   *databaseURLFile,
		outputRoot:        *outputRoot,
		authorizationFile: *authorizationFile,
		maintenanceEpoch:  *maintenanceEpoch,
	}, nil
}

func loadUploadRecoveryExportInputs(command uploadRecoveryCommand) (uploadRecoveryExportInputs, error) {
	databaseURL, err := safefile.ReadExactLineWithinParent(command.databaseURLFile, 4096)
	if err != nil {
		return uploadRecoveryExportInputs{}, errUploadRecoveryInput
	}
	authorization, err := safefile.ReadExactLineWithinParent(command.authorizationFile, 64<<10)
	if err != nil {
		clear(databaseURL)
		return uploadRecoveryExportInputs{}, errUploadRecoveryInput
	}
	return uploadRecoveryExportInputs{
		databaseURL:   append([]byte(nil), databaseURL...),
		authorization: append([]byte(nil), authorization...),
	}, nil
}

func (inputs *uploadRecoveryExportInputs) clear() {
	if inputs == nil {
		return
	}
	clear(inputs.databaseURL)
	clear(inputs.authorization)
}

func validUploadRecoveryPath(value string) bool {
	return value != "" &&
		len(value) <= 4096 &&
		value == strings.TrimSpace(value) &&
		!strings.ContainsRune(value, '\x00') &&
		filepath.IsAbs(value) &&
		filepath.Clean(value) == value
}
