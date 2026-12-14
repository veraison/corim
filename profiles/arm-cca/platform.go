// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package arm_cca

import (
	"fmt"
	"regexp"

	"github.com/veraison/corim/comid"
	"github.com/veraison/corim/corim"
	"github.com/veraison/corim/extensions"
	"github.com/veraison/corim/profiles/common/arm"
)

const PlatformProfileURI = "tag:arm.com,2025:endorsements/cca_platform#1.0.0"

// CCA Platform measurement key constants
const (
	CCASoftwareComponentMkey          = "cca.software-component"
	CCAPlatformConfigMkey             = "cca.platform-config"
	CCAPlatformManufacturingConfigKey = "cca.platform-manufacturing-config"
)

func init() {
	profileID := corim.MustNewURIProfile(PlatformProfileURI)

	extMap := extensions.NewMap().
		Add(comid.ExtTriples, &PlatformTriplesExtensions{})

	if err := corim.RegisterProfile(profileID, extMap); err != nil {
		panic(err)
	}
}

// PlatformTriplesExtensions provides CCA Platform-specific validation for Triples
type PlatformTriplesExtensions struct{}

// ValidTriples implements ITriplesConstrainer to enforce CCA Platform-specific constraints
// on the Triples structure. This is called automatically during Triples.Valid().
func (o PlatformTriplesExtensions) ValidTriples(triples *comid.Triples) error {
	// Validate Reference Values (Section 3.1.3)
	if triples.ReferenceValues != nil {
		for i, refVal := range triples.ReferenceValues.Values {
			if err := validateCCAPlatformReferenceValue(&refVal); err != nil {
				return fmt.Errorf("platform reference value at index %d: %w", i, err)
			}
		}
	}

	// Validate Attestation Verification Keys (Section 3.1.4)
	if triples.AttestVerifKeys != nil {
		return arm.ValidateKeyTriples(triples.AttestVerifKeys)
	}

	return nil
}

// validateCCAPlatformReferenceValue validates a Reference Value of CCA Platform Endorsements.
func validateCCAPlatformReferenceValue(refVal *comid.ValueTriple) error {
	// Validate Implementation ID in Environment (Section 3.1.2)
	if err := arm.ValidateImplementationID(&refVal.Environment, ""); err != nil {
		return fmt.Errorf("environment: %w", err)
	}

	// Track what we find
	var hasSoftwareComponent bool
	platformConfigCount := 0
	platformManufacturingConfigCount := 0
	rotpkRegexp := regexp.MustCompile(
		`^cca\.rotpk\.[CD]M\.[0-5]$`,
	)

	for j := range refVal.Measurements.Values {
		measurement := &refVal.Measurements.Values[j]

		// Validate mkey is set
		if measurement.Key == nil || !measurement.Key.IsSet() {
			return fmt.Errorf("measurement at index %d: mkey is mandatory but not set", j)
		}

		// mkey must be string type
		if measurement.Key.Type() != comid.StringType {
			return fmt.Errorf("measurement at index %d: mkey must be of type 'string', got '%s'",
				j, measurement.Key.Type())
		}

		mkeyVal := measurement.Key.Value.String()

		switch mkeyVal {
		case CCASoftwareComponentMkey:
			// Validate software component
			if err := arm.ValidatePlatformSoftwareComponent(measurement); err != nil {
				return fmt.Errorf("measurement at index %d: %w", j, err)
			}
			hasSoftwareComponent = true

		case CCAPlatformConfigMkey:
			// Validate platform configuration
			if err := arm.ValidateArmPlatformConfig(measurement); err != nil {
				return fmt.Errorf("measurement at index %d: %w", j, err)
			}
			platformConfigCount++
			if platformConfigCount > 1 {
				return fmt.Errorf("only one platform-config measurement allowed per triple, found %d",
					platformConfigCount)
			}

		case CCAPlatformManufacturingConfigKey:
			// Validate platform manufacturing configuration
			if err := arm.ValidateArmPlatformManufacturingConfig(measurement); err != nil {
				return fmt.Errorf("measurement at index %d: %w", j, err)
			}
			platformManufacturingConfigCount++
			if platformManufacturingConfigCount > 1 {
				return fmt.Errorf("only one platform-manufacturing-config measurement allowed per triple, found %d",
					platformManufacturingConfigCount)
			}

		default:

			// Check for TBB ROTPK in the MKey
			if rotpkRegexp.MatchString(mkeyVal) {
				if err := arm.ValidatePlatformTBBRoTPK(measurement.Val.CryptoKeys); err != nil {
					return fmt.Errorf("measurement at index %d: %w", j, err)
				} else {
					continue
				}
			}

			return fmt.Errorf("measurement at index %d: invalid mkey %q, expected %q or %q",
				j, mkeyVal, CCASoftwareComponentMkey, CCAPlatformConfigMkey)
		}
	}

	// At least one software component is required
	if !hasSoftwareComponent {
		return fmt.Errorf("at least one software component measurement is required")
	}

	// platform-config is optional, but only one entry is allowed.
	if platformConfigCount > 1 {
		return fmt.Errorf("only one platform-config measurement allowed per triple, found %d",
			platformConfigCount)
	}

	return nil
}
