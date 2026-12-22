package config

import (
	"errors"
	"strings"
	"testing"

	"github.com/btcsuite/btcd/btcutil/bech32"
)

func TestValidateWallet(t *testing.T) {
	segwit := "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	taproot := "bc1p0xlxvlhemja6c4dqv22uapctqupfhlxm9h8z3k2e72q4k9hcz7vqzk5jj0"

	tests := []struct {
		name    string
		address string
		want    error
	}{
		{"segwit", segwit, nil},
		{"taproot", taproot, nil},
		{"uppercase", strings.ToUpper(segwit), nil},
		{"empty", "", ErrWalletRequired},
		{"invalid checksum", segwit[:len(segwit)-1] + "q", ErrWalletInvalid},
		{"mixed case", "BC" + segwit[2:], ErrWalletInvalid},
		{"leading space", " " + segwit, ErrWalletInvalid},
		{"trailing space", segwit + " ", ErrWalletInvalid},
		{"invalid input", "invalid-address", ErrWalletInvalid},
		{"too long", strings.Repeat("a", 91), ErrWalletInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateWallet(tt.address)

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}

			if err != nil && tt.address != "" &&
				strings.Contains(err.Error(), tt.address) {
				t.Fatal("address leaked in error")
			}
		})
	}
}

func TestWalletNetworkAndEncoding(t *testing.T) {
	program, err := bech32.ConvertBits(make([]byte, 20), 8, 5, true)
	if err != nil {
		t.Fatal(err)
	}

	data := append([]byte{0}, program...)

	testnet, err := bech32.Encode("tb", data)
	if err != nil {
		t.Fatal(err)
	}

	if !errors.Is(ValidateWallet(testnet), ErrWalletNetwork) {
		t.Fatal("testnet address accepted")
	}

	wrongEncoding, err := bech32.EncodeM("bc", data)
	if err != nil {
		t.Fatal(err)
	}

	if !errors.Is(ValidateWallet(wrongEncoding), ErrWalletInvalid) {
		t.Fatal("incorrect checksum encoding accepted")
	}
}
