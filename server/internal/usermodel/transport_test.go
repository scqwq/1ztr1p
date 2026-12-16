package usermodel

import (
	"net/netip"
	"testing"
)

func TestPublicAddress(t *testing.T) {
	for _, tc := range []struct {
		address string
		allowed bool
	}{
		{"8.8.8.8", true},
		{"2606:4700:4700::1111", true},
		{"127.0.0.1", false},
		{"10.0.0.1", false},
		{"100.64.0.1", false},
		{"169.254.169.254", false},
		{"168.63.129.16", false},
		{"::ffff:192.168.1.1", false},
		{"::1", false},
		{"fd00::1", false},
		{"64:ff9b::a00:1", false},
		{"2002:a00:1::1", false},
	} {
		if result := publicAddress(netip.MustParseAddr(tc.address)); result != tc.allowed {
			t.Errorf("publicAddress(%s) = %t, want %t", tc.address, result, tc.allowed)
		}
	}
}

func TestModelURL(t *testing.T) {
	if got, err := normalizeURL(" https://models.example.com:8443/openai/v1/ "); err != nil || got != "https://models.example.com:8443/openai/v1" {
		t.Fatalf("normalizeURL = %q, %v", got, err)
	}
	for _, address := range []string{
		"http://models.example.com/v1",
		"https://localhost/v1",
		"https://127.0.0.1/v1",
		"https://[::1]/v1",
		"https://user@models.example.com",
		"https://models.example.com/v1?key=unused",
		"https://models.example.com:0/v1",
	} {
		if _, err := normalizeURL(address); err == nil {
			t.Errorf("accepted %s", address)
		}
	}
}

func TestEncryptedKeyIsBoundToTheAccountAndEndpoint(t *testing.T) {
	const base = "https://models.example.com/v1"
	const secret = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	store, err := NewStore(nil, secret)
	if err != nil {
		t.Fatal(err)
	}
	data := associatedData(1, base)
	ciphertext := store.aead.Seal(nil, nil, []byte("test-key"), data)
	clear, err := store.aead.Open(nil, nil, ciphertext, data)
	if string(clear) != "test-key" || err != nil {
		t.Fatalf("decrypt = %q, %v", clear, err)
	}
	for _, other := range [][]byte{associatedData(2, base), associatedData(1, "https://other.example.com")} {
		if _, err := store.aead.Open(nil, nil, ciphertext, other); err == nil {
			t.Fatal("ciphertext was accepted in a different account or endpoint")
		}
	}
}
