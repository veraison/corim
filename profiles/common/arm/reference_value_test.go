// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package arm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/profiles/common/arm/testhelpers"
)

// Test validateCCASignerID
func TestValidateCCASignerID_ValidAndInvalidLengths(t *testing.T) {
	testCases := []struct {
		title           string
		length          int
		shouldError     bool
		expectedMessage string
	}{
		{
			title:       "valid 32 bytes",
			length:      32,
			shouldError: false,
		},
		{
			title:       "valid 48 bytes",
			length:      48,
			shouldError: false,
		},
		{
			title:       "valid 64 bytes",
			length:      64,
			shouldError: false,
		},
		{
			title:           "invalid 0 bytes",
			length:          0,
			shouldError:     true,
			expectedMessage: "must be 32, 48, or 64 bytes",
		},
		{
			title:           "invalid 16 bytes",
			length:          16,
			shouldError:     true,
			expectedMessage: "must be 32, 48, or 64 bytes",
		},
		{
			title:           "invalid 31 bytes",
			length:          31,
			shouldError:     true,
			expectedMessage: "must be 32, 48, or 64 bytes",
		},
		{
			title:           "invalid 33 bytes",
			length:          33,
			shouldError:     true,
			expectedMessage: "must be 32, 48, or 64 bytes",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			key := testhelpers.MustNewTaggedBytesCryptoKey(tc.length)
			keys := comid.NewCryptoKeys()
			keys.Add(key)

			err := validateSignerID(keys, 0, 0)

			if tc.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateCCASignerID_InvalidCases(t *testing.T) {
	testCases := []struct {
		title           string
		keys            *comid.CryptoKeys
		expectedMessage string
	}{
		{
			title:           "nil keys",
			keys:            nil,
			expectedMessage: "cryptokeys (signer-id) is mandatory but not set",
		},
		{
			title:           "empty cryptokeys",
			keys:            comid.NewCryptoKeys(),
			expectedMessage: "cryptokeys must contain exactly one entry",
		},
		{
			title: "multiple entries",
			keys: func() *comid.CryptoKeys {
				keys := comid.NewCryptoKeys()
				keys.Add(testhelpers.MustNewTaggedBytesCryptoKey(32))
				keys.Add(testhelpers.MustNewTaggedBytesCryptoKey(32))
				return keys
			}(),
			expectedMessage: "cryptokeys must contain exactly one entry",
		},
		{
			title: "wrong type (pkix-base64-key instead of bytes)",
			keys: func() *comid.CryptoKeys {
				keys := comid.NewCryptoKeys()
				keys.Add(testhelpers.MustNewPKIXKey())
				return keys
			}(),
			expectedMessage: "must be of type 'bytes'",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			err := validateSignerID(tc.keys, 0, 0)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectedMessage)
		})
	}
}

// Test TestValidateSWComponentDigests
func TestValidateSWComponentDigests_AllCases(t *testing.T) {
	testCases := []struct {
		title           string
		digests         *comid.Digests
		shouldError     bool
		expectedMessage string
	}{
		{
			title: "valid digest with SHA-256 (32 bytes)",
			digests: func() *comid.Digests {
				d := &comid.Digests{}
				d.AddDigest(comid.Sha256, make([]byte, 32))
				return d
			}(),
			shouldError: false,
		},
		{
			title: "valid digest with SHA-384 (48 bytes)",
			digests: func() *comid.Digests {
				d := &comid.Digests{}
				d.AddDigest(comid.Sha384, make([]byte, 48))
				return d
			}(),
			shouldError: false,
		},
		{
			title: "valid digest with SHA-512 (64 bytes)",
			digests: func() *comid.Digests {
				d := &comid.Digests{}
				d.AddDigest(comid.Sha512, make([]byte, 64))
				return d
			}(),
			shouldError: false,
		},
		{
			title:           "nil digests",
			digests:         nil,
			shouldError:     true,
			expectedMessage: "digests field is mandatory",
		},
		{
			title:           "empty digests",
			digests:         &comid.Digests{},
			shouldError:     true,
			expectedMessage: "digests must contain at least one entry",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			err := validateSWComponentDigests(tc.digests)
			if tc.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateArmPlatformCfg_InvalidCases(t *testing.T) {
	testCases := []struct {
		title           string
		meas            *comid.Measurement
		expectedMessage string
	}{
		{
			title: "no mask",
			meas: func() *comid.Measurement {
				mkey, err := comid.NewMkey("cca.platform-config", comid.StringType)
				assert.NoError(t, err)

				data := []byte{1, 2, 3}
				mask := []byte{}
				m := &comid.Measurement{}
				m.Key = mkey
				rv, err := comid.NewRawValueWithMask(data, mask)
				assert.NoError(t, err)
				m.Val.RawValue = rv
				return m
			}(),
			expectedMessage: "raw-value mask cannot be empty",
		},
		{
			title: "no value",
			meas: func() *comid.Measurement {
				mkey, err := comid.NewMkey("cca.platform-config", comid.StringType)
				assert.NoError(t, err)

				mask := []byte{0xF, 0xF, 0xF}
				var data []byte

				m := &comid.Measurement{}
				m.Key = mkey
				rv, err := comid.NewRawValueWithMask(data, mask)
				assert.NoError(t, err)
				m.Val.RawValue = rv
				return m
			}(),
			expectedMessage: "raw-value cannot be empty",
		},
		{
			title: "incorrect type of raw value",
			meas: func() *comid.Measurement {
				mkey, err := comid.NewMkey("cca.platform-config", comid.StringType)
				assert.NoError(t, err)

				mask := []byte{0xF, 0xF, 0xF}
				var data []byte

				m := &comid.Measurement{}
				m.Key = mkey
				m.SetRawValueBytes(mask, data)
				return m
			}(),
			expectedMessage: "raw-value must be of type masked",
		},
		{
			title: "unequal value and mask",
			meas: func() *comid.Measurement {
				mkey, err := comid.NewMkey("cca.platform-config", comid.StringType)
				assert.NoError(t, err)

				data := []byte{1, 2, 3, 4, 5}
				mask := []byte{0x0F, 0x0F}
				m := &comid.Measurement{}
				m.Key = mkey
				rv, err := comid.NewRawValueWithMask(data, mask)
				assert.NoError(t, err)
				m.Val.RawValue = rv
				return m
			}(),
			expectedMessage: "length of raw-value bytes: 5, not equal to length of raw-value mask: 2",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			err := ValidateArmPlatformConfig(tc.meas)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectedMessage)
		})
	}
}

func TestValidateTBBRoTPK_ValidCases(t *testing.T) {
	testCases := []struct {
		title           string
		length          int
		shouldError     bool
		expectedMessage string
	}{
		{
			title:       "valid 32 bytes",
			length:      32,
			shouldError: false,
		},
		{
			title:       "valid 48 bytes",
			length:      48,
			shouldError: false,
		},
		{
			title:       "valid 64 bytes",
			length:      64,
			shouldError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			key := testhelpers.MustNewTaggedBytesCryptoKey(tc.length)
			keys := comid.NewCryptoKeys()
			keys.Add(key)

			err := ValidatePlatformTBBRoTPK(keys)

			if tc.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateTBBRoTPK_InvalidCases(t *testing.T) {
	testCases := []struct {
		title           string
		keys            *comid.CryptoKeys
		expectedMessage string
	}{
		{
			title:           "nil keys",
			keys:            nil,
			expectedMessage: "missing crypto keys for TBB RoTPK reference value",
		},
		{
			title:           "empty cryptokeys",
			keys:            comid.NewCryptoKeys(),
			expectedMessage: "no keys present",
		},
		{
			title: "wrong type (pkix-base64-key instead of bytes)",
			keys: func() *comid.CryptoKeys {
				keys := comid.NewCryptoKeys()
				keys.Add(testhelpers.MustNewPKIXKey())
				return keys
			}(),
			expectedMessage: "must be of type 'bytes'",
		},
		{
			title: "wrong length of key",
			keys: func() *comid.CryptoKeys {
				key := testhelpers.MustNewTaggedBytesCryptoKey(16)
				keys := comid.NewCryptoKeys()
				keys.Add(key)
				return keys
			}(),
			expectedMessage: "expected 32, 48, or 64",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			err := ValidatePlatformTBBRoTPK(tc.keys)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectedMessage)
		})
	}
}
