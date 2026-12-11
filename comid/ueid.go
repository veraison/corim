// Copyright 2021-2024 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package comid

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/fxamacker/cbor/v2"
	"github.com/veraison/eat"
)

const UEIDType = "ueid"

// UEID is an Unique Entity Identifier
type UEID eat.UEID

// MustUEIDFromBytes returns a pointer to a new UEID constructed using the provided
// value. It panics if the provided value does not represent a valid UEID.
func MustUEIDFromBytes(value []byte) *UEID {
	return (*UEID)(eat.MustUEIDFromBytes(value))
}

// UEIDFromBytes returns a pointer to a new UEID constructed using the provided
// value. An error is returned if the provided value does not represent a valid
// UEID.
func UEIDFromBytes(value []byte) (*UEID, error) {
	ret, err := eat.UEIDFromBytes(value)
	if err != nil {
		return nil, err
	}

	return (*UEID)(ret), nil
}

func (o UEID) Empty() bool {
	return len(o.Bytes()) == 0
}

// Valid checks that the target UEID is in one of the defined formats: IMEI, EUI or RAND
func (o UEID) Valid() error {
	if o.Empty() {
		return errors.New("uninitialized UEID")
	}

	return nil
}

func (o UEID) String() string {
	return base64.RawURLEncoding.EncodeToString(o.Bytes())
}

func (o UEID) Bytes() []byte {
	return (*eat.UEID)(&o).Bytes()
}

func (o UEID) MarshalJSON() ([]byte, error) {
	return (*eat.UEID)(&o).MarshalJSON()
}

func (o *UEID) UnmarshalJSON(data []byte) error {
	return (*eat.UEID)(o).UnmarshalJSON(data)
}

func (o UEID) MarshalCBOR() ([]byte, error) {
	return (*eat.UEID)(&o).MarshalCBOR()
}

func (o *UEID) UnmarshalCBOR(data []byte) error {
	return (*eat.UEID)(o).UnmarshalCBOR(data)
}

// TaggedUEID is an alias to allow automatic tagging of an UEID type
type TaggedUEID UEID

func NewTaggedUEID(val any) (*TaggedUEID, error) {
	var ret TaggedUEID

	if val == nil {
		return &ret, nil
	}

	var bytes []byte
	var err error

	switch t := val.(type) {
	case string:
		bytes, err = base64.RawURLEncoding.DecodeString(t)
		if err != nil {
			return nil, fmt.Errorf("bad UEID: %w", err)
		}
	case []byte:
		bytes = t
	case TaggedUEID:
		bytes = append(bytes, t.Bytes()...)
	case *TaggedUEID:
		bytes = append(bytes, t.Bytes()...)
	case UEID:
		bytes = append(bytes, t.Bytes()...)
	case *UEID:
		bytes = append(bytes, t.Bytes()...)
	case eat.UEID:
		bytes = append(bytes, t.Bytes()...)
	case *eat.UEID:
		bytes = append(bytes, t.Bytes()...)
	default:
		return nil, fmt.Errorf("unexpeted type for UEID: %T", t)
	}

	eatUEID, err := eat.UEIDFromBytes(bytes)
	if err != nil {
		return nil, err
	}

	ret = TaggedUEID(*eatUEID)

	return &ret, nil
}

func (o TaggedUEID) Valid() error {
	return UEID(o).Valid()
}

func (o TaggedUEID) String() string {
	return UEID(o).String()
}

func (o TaggedUEID) Type() string {
	return "ueid"
}

func (o TaggedUEID) Bytes() []byte {
	return (*UEID)(&o).Bytes()
}

func (o TaggedUEID) MarshalJSON() ([]byte, error) {
	return (*UEID)(&o).MarshalJSON()
}

func (o *TaggedUEID) UnmarshalJSON(data []byte) error {
	return (*UEID)(o).UnmarshalJSON(data)
}

func (o TaggedUEID) MarshalCBOR() ([]byte, error) {
	bytes, err := (*eat.UEID)(&o).MarshalCBOR()
	if err != nil {
		return nil, err
	}

	return cbor.Marshal(cbor.RawTag{
		Number:  550,
		Content: bytes,
	})
}

func (o *TaggedUEID) UnmarshalCBOR(data []byte) error {
	var tag cbor.RawTag
	if err := cbor.Unmarshal(data, &tag); err != nil {
		return err
	}

	if tag.Number != 550 {
		return fmt.Errorf("expected tag 550, got %d", tag.Number)
	}

	return (*eat.UEID)(o).UnmarshalCBOR(tag.Content)
}
