package config

import (
	"errors"

	"github.com/btcsuite/btcd/btcutil/bech32"
)

var (
	ErrWalletRequired    = errors.New("bitcoin receiving address required")
	ErrWalletInvalid     = errors.New("invalid bitcoin receiving address or checksum")
	ErrWalletNetwork     = errors.New("bitcoin mainnet address required")
	ErrWalletUnsupported = errors.New("unsupported bitcoin address type")
)

// ValidateWallet checks supported mainnet SegWit receiving addresses.
// It never includes the supplied address in an error.
func ValidateWallet(address string) error {
	if address == "" {
		return ErrWalletRequired
	}

	if len(address) > 90 {
		return ErrWalletInvalid
	}

	hrp, data, encoding, err := bech32.DecodeGeneric(address)
	if err != nil || len(data) < 2 {
		return ErrWalletInvalid
	}

	if hrp != "bc" {
		return ErrWalletNetwork
	}

	program, err := bech32.ConvertBits(data[1:], 5, 8, false)
	if err != nil {
		return ErrWalletInvalid
	}

	switch data[0] {
	case 0:
		if encoding != bech32.Version0 {
			return ErrWalletInvalid
		}

		if len(program) != 20 && len(program) != 32 {
			return ErrWalletInvalid
		}

	case 1:
		if encoding != bech32.VersionM {
			return ErrWalletInvalid
		}

		if len(program) != 32 {
			return ErrWalletInvalid
		}

	default:
		return ErrWalletUnsupported
	}

	return nil
}
