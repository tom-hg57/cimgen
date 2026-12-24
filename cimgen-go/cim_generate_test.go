// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"testing"

	"golang.org/x/mod/sumdb/dirhash"
)

func TestGenerate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		lang         string
		version      string
		schema       string
		expectedHash string
	}{
		{"go", CGMES2, CGMES2_SCHEMA, "h1:CxewZkO7yhbxlKrKZDS0Gobcfv0J2iw1LeSjF8wDDcY="},
		{"go", CGMES3, CGMES3_SCHEMA, "h1:VgSwzOxFbLAR7kXnWcMVI60tZq3tUhqujVMqIq5GClI="},
		{"java", CGMES2, CGMES2_SCHEMA, "h1:bJ+Rlz5PizXVgNrfPxpr9C+fM4Xs9mE9DWdG+bPPc4o="},
		{"java", CGMES3, CGMES3_SCHEMA, "h1:4tk15exwLuE4hhGpIgW2E/oGjyqpUEb9HDKV0GgrBPQ="},
	}
	for _, tc := range tests {
		t.Run(tc.lang+"/"+tc.version, func(t *testing.T) {
			t.Parallel()
			generate(t, tc.lang, tc.version, tc.schema, tc.expectedHash)
		})
	}
}

func generate(t *testing.T, lang, version, schema, expectedHash string) {
	t.Helper()
	t.Logf("Start CIM code generation for %s and version %s", lang, version)

	output := t.TempDir()
	t.Logf("Schema pattern: %s", schema)
	t.Logf("Generated source files in: %s", output)

	cimSpec := NewCIMSpecification(version)
	if err := cimSpec.ImportCIMSchemaFiles(schema); err != nil {
		t.Fatalf("Failed to import CIM schema files: %v", err)
	}

	if err := cimSpec.CimGenerate(lang, output); err != nil {
		t.Fatalf("Failed to generate %s code: %v", lang, err)
	}

	hash, err := dirhash.HashDir(output, "", dirhash.Hash1)
	if err != nil {
		t.Fatalf("HashDir failed: %v", err)
	}
	t.Logf("Directory Hash: %s", hash)

	// Test directory hash
	if hash != expectedHash {
		t.Errorf("hash mismatch:\ngot:  %q\nwant: %q", hash, expectedHash)
	}
}
