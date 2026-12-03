// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package coserv

import (
	"reflect"

	cbor "github.com/fxamacker/cbor/v2"
)

var (
	em, emError        = initCBOREncMode()
	dm, dmError        = initCBORDecMode()
	ConciseEvidenceTag = []byte{0xd9, 0x02, 0x3B}
	coservTagMap       = map[uint64]interface{}{}
)

func coservTags() cbor.TagSet {
	opts := cbor.TagOptions{
		EncTag: cbor.EncTagRequired,
		DecTag: cbor.DecTagRequired,
	}

	tags := cbor.NewTagSet()

	for tag, typ := range coservTagMap {
		if err := tags.Add(opts, reflect.TypeOf(typ), tag); err != nil {
			panic(err)
		}
	}

	return tags
}

func initCBOREncMode() (en cbor.EncMode, err error) {
	encOpt := cbor.CoreDetEncOptions()
	encOpt.Time = cbor.TimeRFC3339
	encOpt.TimeTag = cbor.EncTagRequired
	encOpt.NilContainers = cbor.NilContainerAsEmpty
	return encOpt.EncModeWithTags(coservTags())
}

func initCBORDecMode() (dm cbor.DecMode, err error) {
	decOpt := cbor.DecOptions{
		IndefLength: cbor.IndefLengthAllowed,
	}
	return decOpt.DecModeWithTags(coservTags())
}

func init() {
	if emError != nil {
		panic(emError)
	}
	if dmError != nil {
		panic(dmError)
	}
}
