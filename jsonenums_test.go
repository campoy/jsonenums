package main

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSourceFileArguments(t *testing.T) {
	dir, err := ioutil.TempDir("", "jsonenums")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	first := filepath.Join(dir, "enums.go")
	second := filepath.Join(dir, "more.go")
	if err := ioutil.WriteFile(first, []byte("package model\ntype AccountType int\nconst Basic AccountType = 0"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ioutil.WriteFile(second, []byte("package model\nconst Premium AccountType = 1"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		files []string
		want  []string
	}{
		{[]string{first}, []string{"Basic"}},
		{[]string{first, second}, []string{"Basic", "Premium"}},
	} {
		pkg, outputDir, err := parseInput(test.files)
		if err != nil {
			t.Fatal(err)
		}
		if pkg.Name != "model" || outputDir != dir {
			t.Fatalf("got package %q in %q, want model in %q", pkg.Name, outputDir, dir)
		}
		got, err := pkg.ValuesOfType("AccountType")
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("values for %v = %v, want %v", test.files, got, test.want)
		}
	}
}
