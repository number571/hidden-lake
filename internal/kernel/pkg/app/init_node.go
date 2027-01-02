package app

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/storage/cache"
	"github.com/number571/go-peer/pkg/storage/database"
	"github.com/number571/hidden-lake/build"
	"github.com/number571/hidden-lake/pkg/api/kernel/client/alg"
	"github.com/number571/hidden-lake/pkg/network"
	"github.com/number571/hidden-lake/pkg/network/adapters"
	"github.com/number571/hidden-lake/pkg/network/adapters/http"

	"github.com/number571/hidden-lake/internal/kernel/internal/handler"
	hlk_settings "github.com/number571/hidden-lake/internal/kernel/pkg/settings"
)

func (p *sApp) initAnonNode(pAuthToken string) error {
	var (
		cfg           = p.fCfgW.GetConfig()
		cfgSettings   = cfg.GetSettings()
		buildSettings = build.GetSettings()
	)

	kvDatabase, err := database.NewKVDatabase(filepath.Join(p.fPathTo, hlk_settings.CPathDB))
	if err != nil {
		return errors.Join(ErrOpenKVDatabase, err)
	}

	adapterSettings := adapters.NewSettings(&adapters.SSettings{
		FWorkSizeBits:     cfgSettings.GetWorkSizeBits(),
		FNetworkKey:       cfgSettings.GetNetworkKey(),
		FMessageSizeBytes: cfgSettings.GetMessageSizeBytes(),
	})

	node, err := network.NewHiddenLakeNode(
		network.NewSettings(&network.SSettings{
			FAdapterSettings: adapterSettings,
			FQBPSettings: &network.SQBPSettings{
				FIsDisabled:               cfgSettings.GetAnonymityAlgType() != alg.CQBPAlg,
				FGeneratePeriod:           cfgSettings.GetQueuePeriod(),
				FNumberOfConsumers:        cfgSettings.GetQBPConsumers(),
				FSwitchRandomKeyAfterIter: network.CDefaultSwitchRandomKeyAfterIter,
			},
			FServeSettings: &network.SServeSettings{
				FServiceName:  hlk_settings.GetAppShortNameFMT(),
				FLogger:       p.fAnonLogger,
				FFetchTimeout: cfgSettings.GetFetchTimeout(),
				FPowParallel:  cfgSettings.GetPowParallel(),
			},
		}),
		p.fScheme,
		layer2.NewKeysContainer(),
		kvDatabase,
		// TODO: relay mode
		http.NewHTTPAdapter(
			http.NewSettings(&http.SSettings{
				FAdapterSettings: adapterSettings,
				FServeSettings: &http.SServeSettings{
					FAddress:     fmt.Sprintf("localhost:%d", cfg.GetAddress().GetExternal()),
					FAuthToken:   pAuthToken,
					FSubscribeID: fmt.Sprintf("%s-%s", hlk_settings.CAppShortName, random.NewRandom().GetString(16)),
					FDataBrokerParams: [2]uint64{
						buildSettings.FNetworkManager.FMessageBuffer,
						buildSettings.FNetworkManager.FConnNumLimit,
					},
					FReadTimeout:   buildSettings.GetHttpReadTimeout(),
					FHandleTimeout: buildSettings.GetHttpHandleTimeout(),
				},
			}),
			cache.NewLRUCache(buildSettings.FStorageManager.FCacheHashesCap),
			func() []string {
				endpoints := p.fCfgW.GetConfig().GetEndpoints()
				result := make([]string, 0, len(endpoints))
				for _, v := range endpoints {
					result = append(result, fmt.Sprintf("localhost:%d", v))
				}
				return result
			},
		),
		handler.HandleServiceFunc(cfg, pAuthToken, p.fAnonLogger),
	)
	if err != nil {
		return errors.Join(ErrCreateNode, kvDatabase.Close(), err)
	}

	for _, k := range cfg.GetFriends() {
		key := k.GetOriginal()
		if ok := node.GetOriginNode().GetKeysContainer().Add(key); !ok {
			return errors.Join(ErrAddFriendToList, kvDatabase.Close())
		}
	}

	p.fNode = node
	return nil
}
