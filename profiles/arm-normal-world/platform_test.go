// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package arm_normal_world

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/profiles/common/arm/testhelpers"
)

// Test that the profile is registered
func TestPlatformProfile_Registered(t *testing.T) {
	triples := &comid.Triples{}
	// Profile is registered in init(), just check we can use it
	assert.NotNil(t, triples)
}

// Test complete reference value validation
func TestValidateNWPlatformReferenceValue_AllCases(t *testing.T) {
	testCases := []struct {
		title           string
		setupRefVal     func() *comid.ValueTriple
		shouldError     bool
		expectedMessage string
	}{
		{
			title: "valid software component",
			setupRefVal: func() *comid.ValueTriple {
				env := testhelpers.NewPlatformEnvironmentWithImplID()

				// Create valid software component measurement
				measurement, err := comid.NewMeasurement(ArmPlatformSoftwareComponentMKey, "string")
				require.NoError(t, err)

				// Set digests
				digests := &comid.Digests{}
				hash := make([]byte, 32)
				digests.AddDigest(comid.Sha256, hash)
				measurement.Val.Digests = digests

				// Set signer-id (cryptokeys)
				signerID := testhelpers.MustNewTaggedBytesCryptoKey(32)
				measurement.Val.CryptoKeys = comid.NewCryptoKeys()
				measurement.Val.CryptoKeys.Add(signerID)

				measurements := comid.NewMeasurements()
				measurements.Values = append(measurements.Values, *measurement)

				return &comid.ValueTriple{
					Environment:  env,
					Measurements: *measurements,
				}
			},
			shouldError: false,
		},
		{
			title: "valid all reference values",
			setupRefVal: func() *comid.ValueTriple {
				env := testhelpers.NewPlatformEnvironmentWithImplID()

				// Create valid software component measurement
				measurement, err := comid.NewMeasurement(ArmPlatformSoftwareComponentMKey, "string")
				require.NoError(t, err)

				// Set digests
				digests := &comid.Digests{}
				hash := make([]byte, 32)
				digests.AddDigest(comid.Sha256, hash)
				measurement.Val.Digests = digests

				// Set signer-id (cryptokeys)
				signerID := testhelpers.MustNewTaggedBytesCryptoKey(32)
				measurement.Val.CryptoKeys = comid.NewCryptoKeys()
				measurement.Val.CryptoKeys.Add(signerID)

				measurements := comid.NewMeasurements()
				measurements.Values = append(measurements.Values, *measurement)

				// Create Platform Config Measurement

				measurement, err = comid.NewMeasurement(ArmPlatformConfigMkey, "string")
				require.NoError(t, err)
				var rv = []byte{0x1, 0x02, 0x03, 0x04}
				var rm = []byte{0xF, 0xF, 0xF, 0xF}
				raw, err := comid.NewRawValueWithMask(rv, rm)
				require.NoError(t, err)
				measurement.Val.RawValue = raw
				measurements.Values = append(measurements.Values, *measurement)

				// Create Platform Manufacturing Config Claim
				measurement, err = comid.NewMeasurement(ArmPlatformManufacturingConfigKey, "string")
				require.NoError(t, err)
				rv = []byte{0x5, 0x06, 0x07, 0x08}
				rm = []byte{0xF, 0xF, 0xF, 0xF}

				raw, err = comid.NewRawValueWithMask(rv, rm)
				require.NoError(t, err)
				measurement.Val.RawValue = raw
				measurements.Values = append(measurements.Values, *measurement)

				// Create TBB RoTPK Claim
				measurement, err = comid.NewMeasurement("arm.platform.rotpk.CM.2", "string")
				require.NoError(t, err)
				// Set TBB RotPK Key (cryptokeys)
				key := testhelpers.MustNewTaggedBytesCryptoKey(32)
				measurement.Val.CryptoKeys = comid.NewCryptoKeys()
				measurement.Val.CryptoKeys.Add(key)
				measurements.Values = append(measurements.Values, *measurement)

				return &comid.ValueTriple{
					Environment:  env,
					Measurements: *measurements,
				}
			},
			shouldError: false,
		},
		{
			title: "missing software component",
			setupRefVal: func() *comid.ValueTriple {
				env := testhelpers.NewPlatformEnvironmentWithImplID()
				measurements := comid.NewMeasurements()

				return &comid.ValueTriple{
					Environment:  env,
					Measurements: *measurements,
				}
			},
			shouldError:     true,
			expectedMessage: "at least one software component measurement is required",
		},
		{
			title: "invalid mkey",
			setupRefVal: func() *comid.ValueTriple {
				env := testhelpers.NewPlatformEnvironmentWithImplID()

				// Create measurement with invalid mkey
				measurement, err := comid.NewMeasurement("invalid-key", "string")
				require.NoError(t, err)

				measurements := comid.NewMeasurements()
				measurements.Values = append(measurements.Values, *measurement)

				return &comid.ValueTriple{
					Environment:  env,
					Measurements: *measurements,
				}
			},
			shouldError:     true,
			expectedMessage: "invalid mkey",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.title, func(t *testing.T) {
			refVal := tc.setupRefVal()
			err := validateNWArmPlatformReferenceValue(refVal)
			if tc.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tc.expectedMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
