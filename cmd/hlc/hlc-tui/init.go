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
	gKernelAddr     = ""
	gPublisherAddr  = ""
	gNotifierAddr   = ""
	gFilesharerAddr = ""
)

var (
	hlkClient               hlk_client.IClient
	hlsPublisherClient      hls_publisher_client.IClient
	hlsPublisherClientLocal hls_publisher_client.IClient
	hlsNotifierClient       hls_notifier_client.IClient
	hlsFilesharerClient     hls_filesharer_client.IClient
)

func init() {
	kernelAddr := flag.String("kernel", "localhost:9572", "address of the HLK")
	flag.StringVar(kernelAddr, "k", *kernelAddr, "alias for -kernel")

	publisherAddr := flag.String("publisher", "localhost:9551", "address of the HLS=publisher")
	flag.StringVar(publisherAddr, "p", *publisherAddr, "alias for -publisher")

	notifierAddr := flag.String("notifier", "localhost:9591", "address of the HLS=notifier")
	flag.StringVar(notifierAddr, "n", *notifierAddr, "alias for -notifier")

	filesharerAddr := flag.String("filesharer", "localhost:9541", "address of the HLS=filesharer")
	flag.StringVar(filesharerAddr, "f", *filesharerAddr, "alias for -filesharer")

	flag.Parse()

	initClients(*kernelAddr, *publisherAddr, *notifierAddr, *filesharerAddr)
}

func initClients(kernelAddr, publisherAddr, notifierAddr, filesharerAddr string) {
	authToken := os.Getenv(api.CEnvKeyAuthToken)

	gKernelAddr = kernelAddr
	hlkClient = hlk_client.NewClient(
		kernelAddr,
		authToken,
		newHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
	)

	gPublisherAddr = publisherAddr
	hlsPublisherClient = hls_publisher_client.NewClient(
		publisherAddr,
		authToken,
		newHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteEnabledWithoutWaitResponse),
	)

	hlsPublisherClientLocal = hls_publisher_client.NewClient(
		gPublisherAddr,
		authToken,
		newHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		hls_publisher_client.WithPublic(false),
		hls_publisher_client.WithRemoteType(dto.CRemoteDisabled),
	)

	gNotifierAddr = notifierAddr
	hlsNotifierClient = hls_notifier_client.NewClient(
		notifierAddr,
		authToken,
		newHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
		hls_notifier_client.WithWaitResponse(true),
	)

	gFilesharerAddr = filesharerAddr
	hlsFilesharerClient = hls_filesharer_client.NewClient(
		filesharerAddr,
		authToken,
		newHTTPClient(build.GetSettings().GetHttpCallbackTimeout()),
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
