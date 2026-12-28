package main

import (
	"flag"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestCreateConfigPermissions(t *testing.T) {
	dir, err := ioutil.TempDir("", "dashing")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "dashing.json")
	flags := flag.NewFlagSet("create", flag.ContinueOnError)
	flags.String("config", path, "")
	if err := create(cli.NewContext(cli.NewApp(), flags, nil)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0111 != 0 {
		t.Errorf("configuration file is executable: %v", info.Mode())
	}
}
