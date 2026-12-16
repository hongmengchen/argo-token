package main

import (
	"strings"
	"testing"
)

func TestSavingPreservesMaskedForm(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := newModel()
	m.fields[0].SetValue("argo.example")
	m.fields[1].SetValue("secret-in-test")
	m.state = stateWorking
	m.verifying = true
	if s := m.View(); !strings.Contains(s, "grpc-web") || !strings.Contains(s, "验证 token") || strings.Contains(s, "secret-in-test") {
		t.Fatal(s)
	}
}
