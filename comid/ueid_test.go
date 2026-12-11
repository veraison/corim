// Copyright 2024-2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0
package comid

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUEID_constructors(t *testing.T) {
	bytes := MustHexDecode(t, TestUEIDString)
	ueid := MustUEIDFromBytes(bytes)
	assert.Equal(t, bytes, ueid.Bytes())

	ueid, err := UEIDFromBytes(bytes)
	assert.NoError(t, err)
	assert.Equal(t, bytes, ueid.Bytes())

	_, err = UEIDFromBytes([]byte{0xde, 0xad, 0xbe, 0xef})
	assert.ErrorContains(t, err, "invalid UEID type 222")
}

func TestUEID_String(t *testing.T) {
	bytes := MustHexDecode(t, TestUEIDString)
	ueid := MustUEIDFromBytes(bytes)
	assert.Equal(t, base64.RawURLEncoding.EncodeToString(bytes), ueid.String())
}

func Test_NewTaggedUEID(t *testing.T) {
	ueid := UEID(TestUEID)
	tagged := TaggedUEID(TestUEID)
	bytes := MustHexDecode(t, TestUEIDString)

	for _, v := range []any{
		TestUEID,
		&TestUEID,
		ueid,
		&ueid,
		tagged,
		&tagged,
		bytes,
		base64.RawURLEncoding.EncodeToString(bytes),
	} {
		ret, err := NewTaggedUEID(v)
		require.NoError(t, err)
		assert.Equal(t, TestUEID.Bytes(), ret.Bytes())
	}
}

func TestUEID_Empty(t *testing.T) {
	var empty UEID
	assert.True(t, empty.Empty())
	assert.ErrorContains(t, empty.Valid(), "uninitialized UEID")

	nonEmpty := UEID(TestUEID)
	assert.False(t, nonEmpty.Empty())
}
