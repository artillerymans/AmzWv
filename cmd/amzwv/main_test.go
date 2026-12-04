package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHelpAndVersion(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		var out, errOut bytes.Buffer
		code := run([]string{flag}, strings.NewReader(""), &out, &errOut)
		if code != 0 {
			t.Fatalf("%s exit code = %d, stderr = %q", flag, code, errOut.String())
		}
		text := out.String()
		for _, want := range []string{"AMZ 水票计算", "--theme", "Ctrl+C", "支付金额"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s output missing %q", flag, want)
			}
		}
	}

	var out, errOut bytes.Buffer
	if code := run([]string{"--version"}, strings.NewReader(""), &out, &errOut); code != 0 {
		t.Fatalf("--version exit code = %d", code)
	}
	if got := out.String(); got != "amzwv 1.0.0\n" {
		t.Errorf("--version output = %q", got)
	}
}

func TestInvalidArguments(t *testing.T) {
	cases := [][]string{
		{"--theme=neon"},
		{"extra"},
		{"--unknown"},
	}
	for _, args := range cases {
		var out, errOut bytes.Buffer
		if code := run(args, strings.NewReader(""), &out, &errOut); code != 2 {
			t.Errorf("%v exit code = %d, want 2 (stderr %q)", args, code, errOut.String())
		}
	}
}

func TestNonTTYRefusesToStart(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run(nil, strings.NewReader(""), &out, &errOut)
	if code != 1 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(errOut.String(), "交互式终端") {
		t.Errorf("stderr = %q", errOut.String())
	}
}
