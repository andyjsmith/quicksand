package config

import (
	"os"
	"testing"
)

func TestSearchBackwardsWithPartialMatches(t *testing.T) {
	f, err := os.Open("_testdata/magic")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := searchBackwards(f, configMagic)
	if err != nil {
		t.Fatal(err)
	}
	if pos != 1268 {
		t.Fatalf("Expected position to be 1268, got %d", pos)
	}
}

func TestSearchBackwardsAcrossBufferChunks(t *testing.T) {
	f, err := os.Open("_testdata/magic")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := searchBackwards(f, []byte{0x12, 0x34, 0x56, 0x78})
	if err != nil {
		t.Fatal(err)
	}
	if pos != 4095 {
		t.Fatalf("Expected position to be 4095, got %d", pos)
	}
}

func TestSearchBackwardsNotFound(t *testing.T) {
	f, err := os.Open("_testdata/magic")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	pos, err := searchBackwards(f, []byte{0xff, 0xff, 0xff, 0xff})
	if err == nil {
		t.Fatal(err)
	}
	if pos != -1 {
		t.Fatalf("Expected position to be -1, got %d", pos)
	}
}

func TestLoadFromFile(t *testing.T) {
	c, err := loadFromFile("_testdata/config_file", true)
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("Expected config to be non-nil")
	}

	if c.Version != 1 {
		t.Errorf("Expected version to be 1, got %d", c.Version)
	}
	if c.NetworkInterface != "AAA" {
		t.Errorf("Expected network interface to be AAA, got %s", c.NetworkInterface)
	}
	if c.SharedFilesDir != "BBBB" {
		t.Errorf("Expected shared files dir to be BBBB, got %s", c.SharedFilesDir)
	}
}
