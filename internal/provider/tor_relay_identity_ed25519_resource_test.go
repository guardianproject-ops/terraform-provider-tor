// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (c) 2025 Abel Luck <abel@guardianproject.info>

package provider

import (
	"encoding/base64"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTorRelayIdentityEd25519Resource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccTorRelayIdentityEd25519ResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("tor_relay_identity_ed25519.test", "algorithm", "Ed25519"),
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "id"),
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "private_key_pem"),
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "public_key_pem"),
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "public_key_fingerprint_sha256"),
					// Verify PEM format
					resource.TestMatchResourceAttr("tor_relay_identity_ed25519.test", "private_key_pem", regexp.MustCompile(`^-----BEGIN PRIVATE KEY-----`)),
					resource.TestMatchResourceAttr("tor_relay_identity_ed25519.test", "public_key_pem", regexp.MustCompile(`^-----BEGIN PUBLIC KEY-----`)),
					resource.TestMatchResourceAttr("tor_relay_identity_ed25519.test", "public_key_fingerprint_sha256", regexp.MustCompile(`^[A-Za-z0-9+/]{43}$`)),
				),
			},
		},
	})
}

func TestTorEd25519FingerprintGeneration(t *testing.T) {
	testPubKeyBase64 := "PT0gZWQyNTUxOXYxLXB1YmxpYzogdHlwZTAgPT0AAAB6UEqfT3OvqdpNfw/rbOucsc5AXRUw4lcy/SaWxruoYA=="
	expectedFingerprint := "elBKn09zr6naTX8P62zrnLHOQF0VMOJXMv0mlsa7qGA"
	
	pubKeyBytes, err := base64.StdEncoding.DecodeString(testPubKeyBase64)
	if err != nil {
		t.Fatalf("Failed to decode test public key: %v", err)
	}
	
	actualFingerprint := base64.StdEncoding.EncodeToString(pubKeyBytes[32:])
	actualFingerprint = regexp.MustCompile(`=*$`).ReplaceAllString(actualFingerprint, "")
	
	if actualFingerprint != expectedFingerprint {
		t.Errorf("Expected fingerprint %s, got %s", expectedFingerprint, actualFingerprint)
	}
}

func TestAccTorRelayIdentityEd25519TorFormat(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTorRelayIdentityEd25519ResourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "private_key_tor"),
					resource.TestCheckResourceAttrSet("tor_relay_identity_ed25519.test", "public_key_tor"),
					resource.TestMatchResourceAttr("tor_relay_identity_ed25519.test", "private_key_tor", regexp.MustCompile(`^[A-Za-z0-9+/]+=*$`)),
					resource.TestMatchResourceAttr("tor_relay_identity_ed25519.test", "public_key_tor", regexp.MustCompile(`^[A-Za-z0-9+/]+=*$`)),
				),
			},
		},
	})
}

func TestTorEd25519FormatEncoding(t *testing.T) {
	testPubKeyBase64 := "PT0gZWQyNTUxOXYxLXB1YmxpYzogdHlwZTAgPT0AAAB6UEqfT3OvqdpNfw/rbOucsc5AXRUw4lcy/SaWxruoYA=="
	
	pubKeyBytes, err := base64.StdEncoding.DecodeString(testPubKeyBase64)
	if err != nil {
		t.Fatalf("Failed to decode test public key: %v", err)
	}
	
	if len(pubKeyBytes) != 64 {
		t.Errorf("Expected public key to be 64 bytes, got %d", len(pubKeyBytes))
	}
	
	expectedHeader := "== ed25519v1-public: type0 =="
	actualHeader := string(pubKeyBytes[:len(expectedHeader)])
	if actualHeader != expectedHeader {
		t.Errorf("Expected header %q, got %q", expectedHeader, actualHeader)
	}
}

const testAccTorRelayIdentityEd25519ResourceConfig = `
resource "tor_relay_identity_ed25519" "test" {}
`
