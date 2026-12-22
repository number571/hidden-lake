package env

import (
	"os"
	"testing"
)

func TestLoadEnv(t *testing.T) {
	ok, err := LoadEnv("./testdata/.env_not_exist")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("success load not exist .env")
	}

	ok, err = LoadEnv("./testdata/.env")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("failed load .env")
	}

	if os.Getenv("TEST_KEY_1") != "A" {
		t.Fatal("failed load value by key (1)")
	}
	if os.Getenv("TEST_KEY_2") != "B" {
		t.Fatal("failed load value by key (2)")
	}
	if os.Getenv("TEST_KEY_3") != "C" {
		t.Fatal("failed load value by key (3)")
	}
}
