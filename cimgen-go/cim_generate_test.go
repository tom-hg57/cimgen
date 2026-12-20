// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"log"
	"testing"

	"golang.org/x/mod/sumdb/dirhash"
)

func TestGenerateGoCGMES2(t *testing.T) {
	testGenerateGo(t, CGMES2, CGMES2_SCHEMA, "output/_go_test.v2", "h1:jzd6Rv+3XEQ+KdJovfON2Vd/qaCHoDpPXF6VKj3mILo=")
}

func TestGenerateGoCGMES3(t *testing.T) {
	testGenerateGo(t, CGMES3, CGMES3_SCHEMA, "output/_go_test.v3", "h1:/IoUALAnBP3SsVQRdVPBbImn0GJTpje+Ipd5ArsAnvU=")
}

func testGenerateGo(t *testing.T, cgmesVersion, schemaPattern, outputDir, expectedHash string) {
	t.Logf("Start CIM code generation test for %s", cgmesVersion)

	cimSpec := NewCIMSpecification(cgmesVersion)
	err := cimSpec.ImportCIMSchemaFiles(schemaPattern)
	if err != nil {
		t.Fatalf("ImportCIMSchemaFiles failed: %v", err)
	}

	err = cimSpec.GenerateGo(outputDir)
	if err != nil {
		t.Fatalf("GenerateGo failed: %v", err)
	}

	hash, err := dirhash.HashDir(outputDir, "", dirhash.Hash1)
	if err != nil {
		log.Fatal(err)
	}
	t.Logf("Directory Hash: %s", hash)

	// Test directory hash
	if hash != expectedHash {
		t.Error("CIM code generation test failed, output file hash does not match expected hash")
	}
}
