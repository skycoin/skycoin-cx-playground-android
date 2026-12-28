package main

import (
	"testing"

	"github.com/skycoin/skycoin-cx-playground-android/manifest"
)

func TestListRankOrder(t *testing.T) {
	order := []*manifest.Manifest{
		{Name: "Femtoclaw TUI", Kind: terminalKind},
		{Name: "Keyboard"},
		{Name: "Benchmark: loops"},
		{Name: "Programs: loader", Kind: "loader", Description: "Test demo: loads a program"},
	}
	for i, m := range order {
		if rank := listRank(m); rank != i {
			t.Errorf("%s: rank %d, want %d", m.Name, rank, i)
		}
	}
}
