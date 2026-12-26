package config

import (
	"fmt"
	"os"
	"testing"
)

const (
	tcConfigFileTemplate = "config_test_%d.txt"
)

const (
	tcLogging    = true
	tcConfigFile = "config_test.txt"
)

const (
	tcConfigTemplate = `settings:
  pages_limit: %d
  page_offset: %d
  retry_num: %d
logging:
  - info
  - %s
address:
  external: '%s'
connection: '%s'`
)

const (
	tcAddressIncoming   = "address_incoming"
	tcConnectionService = "connection_service"
	tcMessageSize       = (1 << 20)
	tcPagesLimit        = 999
	tcPageOffset        = 10
	tcRetryNum          = 2
)

func TestError(t *testing.T) {
	t.Parallel()

	str := "value"
	err := &SError{str}
	if err.Error() != errPrefix+str {
		t.Fatal("incorrect err.Error()")
	}
}

func testNewConfigString() string {
	return fmt.Sprintf(
		tcConfigTemplate,
		tcPagesLimit,
		tcPageOffset,
		tcRetryNum,
		"erro",
		tcAddressIncoming,
		tcConnectionService,
	)
}

func testNewConfigStringWithInvalidLogging() string {
	return fmt.Sprintf(
		tcConfigTemplate,
		tcPagesLimit,
		tcPageOffset,
		tcRetryNum,
		"erro111",
		tcAddressIncoming,
		tcConnectionService,
	)
}

func testConfigDefaultInit(configPath string) {
	_ = os.WriteFile(configPath, []byte(testNewConfigString()), 0600)
}

func testConfigDefaultInitWithInvalidLogging(configPath string) {
	_ = os.WriteFile(configPath, []byte(testNewConfigStringWithInvalidLogging()), 0600)
}

func TestConfig(t *testing.T) {
	t.Parallel()

	_ = os.Remove(tcConfigFile)
	if _, err := LoadConfig(tcConfigFile); err == nil {
		t.Fatal("success load config with not exist")
	}

	testConfigDefaultInit(tcConfigFile)
	defer func() { _ = os.Remove(tcConfigFile) }()

	if _, err := BuildConfig(tcConfigFile, &SConfig{}); err == nil {
		t.Fatal("success build config with already exist")
	}

	cfg, err := LoadConfig(tcConfigFile)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.GetLogging().HasInfo() != tcLogging {
		t.Fatal("logging.info is invalid")
	}

	if cfg.GetLogging().HasErro() != tcLogging {
		t.Fatal("logging.erro is invalid")
	}

	if cfg.GetLogging().HasWarn() == tcLogging {
		t.Fatal("logging.warn is invalid")
	}

	if cfg.GetAddress().GetExternal() != tcAddressIncoming {
		t.Fatal("address.incoming is invalid")
	}

	if cfg.GetConnection() != tcConnectionService {
		t.Fatal("connection.service is invalid")
	}

	if cfg.GetSettings().GetPageOffset() != tcPageOffset {
		t.Fatal("settings.page_offset is invalid")
	}

	if cfg.GetSettings().GetRetryNum() != tcRetryNum {
		t.Fatal("settings.retry_num is invalid")
	}

	_ = os.Remove(tcConfigFile)
	testConfigDefaultInitWithInvalidLogging(tcConfigFile)

	if _, err := LoadConfig(tcConfigFile); err == nil {
		t.Fatal("success init config with invalid logging")
	}
}
