package main

import (
	"os"
	"testing"
)

func TestGenerateCircleLogo(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("resource/logo-circle", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("resource/logo-circle/xyz campus.svg", []byte("<svg/>"), 0644); err != nil {
		t.Fatal(err)
	}
	main()
	b, e := os.ReadFile("output/XYZ.svg")
	if e != nil || string(b) != "<svg/>" {
		t.Fatal(e)
	}
}
