package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/internal/services/filesharer/pkg/settings"
	"github.com/number571/hidden-lake/internal/utils/api"
	"github.com/number571/hidden-lake/internal/utils/flag"
	"github.com/number571/hidden-lake/internal/utils/help"
	pkg_api "github.com/number571/hidden-lake/pkg/api"
	hls_filesharer_client "github.com/number571/hidden-lake/pkg/api/services/filesharer/client"
	"github.com/number571/hidden-lake/pkg/api/services/filesharer/client/dto"
)

var (
	gFlags = flag.NewFlagsBuilder(
		flag.NewFlagBuilder("-v", "--version").
			WithDescription("print version of application"),
		flag.NewFlagBuilder("-h", "--help").
			WithDescription("print information about application"),
		flag.NewFlagBuilder("-s", "--service").
			WithDescription("set internal address of the HLS").
			WithDefinedValue("9541"),
		flag.NewFlagBuilder("-f", "--friend").
			WithDescription("set alias name of the friend").
			WithDefinedValue(""),
		flag.NewFlagBuilder("-p", "--path").
			WithDescription("set path to load files").
			WithDefinedValue("."),
		flag.NewFlagBuilder("-t", "--type").
			WithDescription("set type [local|personal|public]").
			WithDefinedValue("personal"),
		flag.NewFlagBuilder("-d", "--do").
			WithDescription("set runner [list|info|download|upload|delete|proc|cancel]").
			WithDefinedValue(""),
		flag.NewFlagBuilder("-a", "--arg").
			WithDescription("set argument for runner <page|file>").
			WithDefinedValue(""),
	).Build()
)

func main() {
	args := os.Args[1:]
	if ok := gFlags.Validate(args); !ok {
		fmt.Fprintln(os.Stderr, "args invalid")
		os.Exit(1)
	}

	if gFlags.Get("-v").GetBoolValue(args) {
		fmt.Println(build.GetVersion())
		return
	}

	if gFlags.Get("-h").GetBoolValue(args) {
		help.Println(settings.CAppFullName+"-cli", settings.CAppDescription, gFlags)
		return
	}

	ctx := context.Background()
	if err := runFunction(ctx, args); err != nil {
		fmt.Fprintln(os.Stderr, "\n", err)
		os.Exit(1)
	}
}

func runFunction(pCtx context.Context, pArgs []string) error { //nolint:gocyclo
	authToken := os.Getenv(pkg_api.CEnvKeyAuthToken)

	inputPath := strings.TrimSuffix(gFlags.Get("-p").GetStringValue(pArgs), "/")
	if err := os.MkdirAll(inputPath, 0700); err != nil {
		return errors.Join(ErrMkdirPath, err)
	}

	stgType := gFlags.Get("-t").GetStringValue(pArgs)
	friend := gFlags.Get("-f").GetStringValue(pArgs)
	do := gFlags.Get("-d").GetStringValue(pArgs)

	var (
		isLocal  = false
		isPublic = false
	)
	switch stgType {
	case "local":
		isLocal = true
	case "personal":
		// used by default
	case "public":
		isPublic = true
	default:
		return ErrUnknownStorageType
	}

	hlfClient := hls_filesharer_client.NewClient(
		uint16(gFlags.Get("-s").GetInt64Value(pArgs)), //nolint:gosec
		authToken,
		api.NewHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		hls_filesharer_client.WithPublic(isPublic),
	)

	switch do {
	case "cancel":
		fileName := gFlags.Get("-a").GetStringValue(pArgs)
		err := hlfClient.DelRemoteFileProc(pCtx, friend, fileName) //nolint:gosec
		if err != nil {
			return err
		}
		fmt.Println("\ncanceled!")
	case "proc":
		fileName := gFlags.Get("-a").GetStringValue(pArgs)
		if fileName == "" {
			procList, err := hlfClient.GetRemoteListProc(pCtx)
			if err != nil {
				return err
			}
			printDownloadProcessList(procList)
			return nil
		}
		downloadProcess, err := hlfClient.GetRemoteFileProc(pCtx, friend, fileName) //nolint:gosec
		if err != nil {
			return err
		}
		printDownloadProcess(downloadProcess)
	case "list":
		var (
			pagesCount uint64
			fileList   []string
			err        error
		)
		page := gFlags.Get("-a").GetInt64Value(pArgs)
		if isLocal {
			pagesCount, fileList, err = hlfClient.GetLocalList(pCtx, friend, uint64(page)) //nolint:gosec
		} else {
			pagesCount, fileList, err = hlfClient.GetRemoteList(pCtx, friend, uint64(page)) //nolint:gosec
		}
		if err != nil {
			return err
		}
		printFileList(pagesCount, fileList)
	case "info":
		var (
			fileInfo dto.IFileInfo
			err      error
		)
		fileName := gFlags.Get("-a").GetStringValue(pArgs)
		if isLocal {
			fileInfo, err = hlfClient.GetLocalFileInfo(pCtx, friend, fileName)
		} else {
			fileInfo, err = hlfClient.GetRemoteFileInfo(pCtx, friend, fileName)
		}
		if err != nil {
			return err
		}
		printFileInfo(fileInfo)
	case "download":
		fileName := gFlags.Get("-a").GetStringValue(pArgs)
		if fileName == "" || fileName == "." || fileName == ".." || strings.ContainsAny(fileName, `/\`) {
			return errors.New("invalid file name") //nolint:err113
		}

		tmpFile, err := os.CreateTemp("", fmt.Sprintf("%s-*.tmp", filepath.Base(fileName))) //nolint: perfsprint
		if err != nil {
			return err
		}

		defer func() {
			_ = tmpFile.Close()
			_ = os.Remove(tmpFile.Name())
		}()

		if isLocal { //nolint: nestif
			err := hlfClient.GetLocalFile(
				&processWriter{fW: tmpFile},
				pCtx,
				friend,
				fileName,
			)
			if err != nil {
				return err
			}
		} else {
			inProcess, err := hlfClient.GetRemoteFile(
				&processWriter{fW: tmpFile},
				pCtx,
				friend,
				fileName,
			)
			if err != nil {
				return err
			}
			if inProcess {
				fmt.Println("\nprocessing...")
				return nil
			}
		}

		fullPath := filepath.Join(inputPath, filepath.Base(fileName))
		if err := copyFile(fullPath, tmpFile); err != nil {
			return err
		}

		fmt.Println("\ndone!")
	case "delete":
		fileName := gFlags.Get("-a").GetStringValue(pArgs)
		if isLocal {
			if err := hlfClient.DelLocalFile(pCtx, friend, fileName); err != nil {
				return err
			}
		} else {
			if err := hlfClient.DelRemoteFile(pCtx, friend, fileName); err != nil {
				return err
			}
		}

		fmt.Println("\ndeleted!")
	case "upload":
		if !isLocal {
			return ErrAvailableOnlyForTypeLocal
		}

		filePath := gFlags.Get("-a").GetStringValue(pArgs)
		file, err := os.Open(filePath) //nolint: gosec
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()

		fileName := filepath.Base(filePath)
		if err := hlfClient.PutLocalFile(pCtx, friend, fileName, file); err != nil {
			return err
		}

		fmt.Println("\nuploaded!")
	default:
		return errors.Join(ErrUnknownAction, errors.New(do)) //nolint:err113
	}

	return nil
}

type processWriter struct {
	fP uint64
	fW io.Writer
}

func (p *processWriter) Write(b []byte) (n int, err error) {
	n, err = p.fW.Write(b)
	p.fP += uint64(n) //nolint: gosec
	fmt.Printf("\rdownloading ... %dB", p.fP)
	return n, err
}

func printDownloadProcessList(pDownloadProcessList []dto.IDownloadProcess) {
	if len(pDownloadProcessList) == 0 {
		fmt.Println("None")
		return
	}
	for _, dp := range pDownloadProcessList {
		printDownloadProcess(dp)
	}
}

func printDownloadProcess(pDP dto.IDownloadProcess) {
	fmt.Printf(
		"Friend: %s\nFileName: %s\nFileSize: %d\nDownload: %d\n\n",
		pDP.GetFriend(),
		pDP.GetFileName(),
		pDP.GetFileSize(),
		pDP.GetDownload(),
	)
}

func printFileList(pPagesCount uint64, pFiles []string) {
	fmt.Printf("Pages: %d\nFiles:\n", pPagesCount)
	for _, file := range pFiles {
		fmt.Println(file)
	}
	fmt.Println()
}

func printFileInfo(pFileInfo dto.IFileInfo) {
	fmt.Printf("Name: %s\nHash: %s\nSize: %d\n\n", pFileInfo.GetName(), pFileInfo.GetHash(), pFileInfo.GetSize())
}

func copyFile(dstFilePath string, tmpFile *os.File) error {
	dstFile, err := os.OpenFile(dstFilePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600) //nolint: gosec
	if err != nil {
		return err
	}
	defer func() { _ = dstFile.Close() }()
	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = io.Copy(dstFile, tmpFile)
	return err
}
