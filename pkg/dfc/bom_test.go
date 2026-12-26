/*
Copyright 2025 Chainguard, Inc.
SPDX-License-Identifier: Apache-2.0
*/

package dfc

import (
	"context"
	"strings"
	"testing"
)

// A UTF-8 byte order mark at the start of the file (common for Dockerfiles
// saved by Windows editors) must not prevent the first instruction from being
// recognized.
func TestParseDockerfileUTF8BOM(t *testing.T) {
	ctx := context.Background()
	content := "\xef\xbb\xbfFROM python:3.12\nRUN apk add curl\n"

	dockerfile, err := ParseDockerfile(ctx, []byte(content))
	if err != nil {
		t.Fatalf("ParseDockerfile failed: %v", err)
	}
	converted, err := dockerfile.Convert(ctx, Options{Organization: "example.com"})
	if err != nil {
		t.Fatalf("Convert failed: %v", err)
	}

	got := converted.String()
	if !strings.Contains(got, "FROM cgr.dev/example.com/python:3.12-dev") {
		t.Errorf("FROM line after BOM was not converted, got:\n%q", got)
	}
	if !strings.Contains(got, "USER root") {
		t.Errorf("expected USER root to be added after FROM, got:\n%q", got)
	}
}
