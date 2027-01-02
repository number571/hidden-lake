package main

import (
	"flag"
	"net/http"
	"os"
	"time"

	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/pkg/api"
	"github.com/number571/hidden-lake/pkg/api/services/publisher/client/dto"

	hlk_client "github.com/number571/hidden-lake/pkg/api/kernel/client"
	hls_filesharer_client "github.com/number571/hidden-lake/pkg/api/services/filesharer/client"
	hls_notifier_client "github.com/number571/hidden-lake/pkg/api/services/notifier/client"
	hls_publisher_client "github.com/number571/hidden-lake/pkg/api/services/publisher/client"
)

var (
	gHiddenLakeVersion = build.GetVersion()
)

var (
	gKernelAddr     = uint64(0)
	gPublisherAddr  = uint64(0)
	gNotifierAddr   = uint64(0)
	gFilesharerAddr = uint64(0)
)

var (
	hlkClient               hlk_client.IClient
	hlsPublisherClient      hls_publisher_client.IClient
	hlsPublisherClientLocal hls_publisher_client.IClient
	hlsNotifierClient       hls_notifier_client.IClient
	hlsFilesharerClient     hls_filesharer_client.IClient
)

func init() {
	kernelAddr := flag.Uint64("kernel", 9572, "address of the HLK")
	flag.Uint64Var(kernelAddr, "k", *kernelAddr, "alias for -kernel")

	publisherAddr := flag.Uint64("publisher", 9551, "address of the HLS=publisher")
	flag.Uint64Var(publisherAddr, "p", *publisherAddr, "alias for -publisher")

	notifierAddr := flag.Uint64("notifier", 9591, "address of the HLS=notifier")
	flag.Uint64Var(notifierAddr, "n", *notifierAddr, "alias for -notifier")

	filesharerAddr := flag.Uint64("filesharer", 9541, "address of the HLS=filesharer")
	flag.Uint64Var(filesharerAddr, "f", *filesharerAddr, "alias for -filesharer")

	flag.Parse()

	initClients(*kernelAddr, *publisherAddr, *notifierAddr, *filesharerAddr)
}

func initClients(kernelAddr, publisherAddr, notifierAddr, filesharerAddr uint64) {
	authToken := os.Getenv(api.CEnvKeyAuthToken)
	timeout := build.GetSettings().GetHttpCallbackTimeout()

	gKernelAddr = kernelAddr
	hlkClient = hlk_client.NewClient(uint16(kernelAddr), authToken, newHTTPClient(timeout)) //nolint:gosec

	gPublisherAddr = publisherAddr
	hlsPublisherClient = hls_publisher_client.NewClient(
		uint16(publisherAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteEnabledWithoutWaitResponse),
	)
	hlsPublisherClientLocal = hls_publisher_client.NewClient(
		uint16(publisherAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteDisabled),
	)

	gNotifierAddr = notifierAddr
	hlsNotifierClient = hls_notifier_client.NewClient(
		uint16(notifierAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_notifier_client.WithWaitResponse(true),
	)

	gFilesharerAddr = filesharerAddr
	hlsFilesharerClient = hls_filesharer_client.NewClient(
		uint16(filesharerAddr), //nolint:gosec
		authToken,
		newHTTPClient(timeout),
		hls_filesharer_client.WithPublic(false),
	)
}

func newHTTPClient(pTimeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: pTimeout,
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
		},
	}
}
