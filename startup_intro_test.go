// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestEmbeddedVuralFrames(t *testing.T) {
	variants, err := decodeIntro()
	if err != nil {
		t.Fatal(err)
	}
	if len(variants) != 4 {
		t.Fatalf("variants: %d", len(variants))
	}
	for _, variant := range variants {
		if len(variant.frames) != 52 {
			t.Fatal("wrong duration")
		}
		for _, frame := range variant.frames {
			for i := 0; i < len(frame); i += 2 {
				if frame[i] < 32 || frame[i] > 126 || frame[i+1] > 2 {
					t.Fatal("untrusted frame cell")
				}
			}
		}
	}
	if selectIntro(variants, 39, 24) != nil || selectIntro(variants, 80, 13) != nil {
		t.Fatal("animation does not fit")
	}
	variant := selectIntro(variants, 90, 30)
	if variant == nil || variant.width != 80 {
		t.Fatal("wrong responsive variant")
	}
	rendered := introFrameANSI(variant, 36, 90, 30, true)
	if !strings.Contains(rendered, "38;2;153;50;204m") {
		t.Fatal("darkorchid mark absent")
	}
	if strings.Contains(introFrameANSI(variant, 36, 90, 30, false), "38;2;") {
		t.Fatal("NO_COLOR ignored")
	}
}

func TestIntroOnlyNeverOpensAccountWhenRedirected(t *testing.T) {
	root := isolateCLI(t)
	var out, stderr bytes.Buffer
	if code := runCLI([]string{"--intro-only"}, &out, &stderr); code != 0 {
		t.Fatalf("exit: %d", code)
	}
	if out.Len() != 0 || stderr.Len() != 0 {
		t.Fatal("redirected intro produced output")
	}
	// An account initialization would create config/data directories.
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("intro touched account storage: %v %v", entries, err)
	}
}
