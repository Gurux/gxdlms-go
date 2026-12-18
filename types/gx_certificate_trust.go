// --------------------------------------------------------------------------
// Gurux Ltd
//
// Copyright (c) Gurux Ltd.
//
// This file is part of Gurux Device Framework.
//
// Commit: $Format:%H$
// Date:   $Format:%cI$
//
// This software is available under either of the following licenses:
//
// 1. GNU General Public License, version 2 only (GPL-2.0-only).
//    See the LICENSE file included with this distribution.
//
// 2. A commercial license granted by Gurux Ltd under a separate written
//    agreement. Use under this option requires a valid commercial license
//    and is governed by the terms of that agreement.
//
// If you have not obtained a commercial license from Gurux Ltd,
// use of this software is governed by GPL-2.0-only.
//
// Commercial licensing: https://www.gurux.fi/
//
// SPDX-License-Identifier: GPL-2.0-only OR LicenseRef-Gurux-Commercial
// --------------------------------------------------------------------------

package types

import (
	"bytes"
	"crypto/sha256"
	"encoding/asn1"

	"math/big"
	"time"
)

// CertificateFingerprint returns the SHA-256 pin identifier for a DER certificate.
func CertificateFingerprint(der []byte) [32]byte { return sha256.Sum256(der) }

type trustProfile struct {
	subject, issuer, tbs, signature []byte
	key                             *verificationPoint
	width, usage, limit, depth      int
	current, ca, anchor, visited    bool
}

type derFields []byte

func (d *derFields) take(tag byte) (asn1.RawValue, bool) {
	var v asn1.RawValue
	rest, err := asn1.Unmarshal(*d, &v)
	if err != nil || v.FullBytes[0] != tag {
		return v, false
	}
	*d = rest
	return v, true
}

func (d *derFields) read(target any) bool {
	rest, err := asn1.Unmarshal(*d, target)
	if err != nil {
		return false
	}
	*d = rest
	return true
}

func dlmsSequence(data []byte) (derFields, bool) {
	d := derFields(data)
	v, ok := d.take(48)
	return v.Bytes, ok && len(d) == 0
}

func trustTitle(data []byte) bool {
	d := derFields(data)
	count := 0
	for len(d) > 0 {
		set, ok := d.take(49)
		if !ok {
			return false
		}
		attrs := derFields(set.Bytes)
		for len(attrs) > 0 {
			var field struct {
				Type  asn1.ObjectIdentifier
				Value asn1.RawValue
			}
			if !attrs.read(&field) {
				return false
			}
			if field.Type.String() != "2.5.4.3" {
				continue
			}
			count++
			if (field.Value.Tag != 12 && field.Value.Tag != 19) || len(field.Value.Bytes) != 16 {
				return false
			}
			for _, ch := range field.Value.Bytes {
				if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
					return false
				}
			}
		}
	}
	return count == 1
}

func (c *trustProfile) extensions(raw []byte) bool {
	list, ok := dlmsSequence(raw)
	if !ok {
		return false
	}
	seen := map[string]bool{}
	for len(list) > 0 {
		ext, ok := list.take(48)
		if !ok {
			return false
		}
		d := derFields(ext.Bytes)
		var oid asn1.ObjectIdentifier
		if !d.read(&oid) || seen[oid.String()] {
			return false
		}
		seen[oid.String()] = true
		var critical bool
		if len(d) > 0 && d[0] == 1 && (!d.read(&critical) || !critical) {
			return false
		}
		var value []byte
		if !d.read(&value) || len(d) != 0 {
			return false
		}
		switch oid.String() {
		case "2.5.29.19":
			flags, ok := dlmsSequence(value)
			if !ok {
				return false
			}
			if len(flags) > 0 && (!flags.read(&c.ca) || !c.ca) {
				return false
			}
			if len(flags) > 0 && (!flags.read(&c.limit) || c.limit < 0 || len(flags) > 0) {
				return false
			}
		case "2.5.29.15":
			var usage asn1.BitString
			left, err := asn1.Unmarshal(value, &usage)
			if err != nil || len(left) != 0 || len(usage.Bytes) != 1 {
				return false
			}
			c.usage = int(usage.Bytes[0])
		default:
			if critical || oid.String() == "2.5.29.30" {
				return false
			}
		}
	}
	return true
}

func rawCertificateSignature(der []byte) (body, plain []byte) {
	return gxSignedObject(der, false)
}

func gxSignedObject(der []byte, request bool) (body, plain []byte) {
	outer, ok := dlmsSequence(der)
	if !ok {
		return nil, nil
	}
	tbs, ok := outer.take(48)
	if !ok {
		return nil, nil
	}
	alg, ok := outer.take(48)
	if !ok {
		return nil, nil
	}
	var oid asn1.ObjectIdentifier
	left, err := asn1.Unmarshal(alg.Bytes, &oid)
	if err != nil || len(left) != 0 {
		return nil, nil
	}
	w := 32
	switch oid.String() {
	case "1.2.840.10045.4.3.2":
	case "1.2.840.10045.4.3.3":
		w = 48
	default:
		return nil, nil
	}
	var signature asn1.BitString
	if !outer.read(&signature) || len(outer) != 0 || signature.BitLength != len(signature.Bytes)*8 {
		return nil, nil
	}
	pair, ok := dlmsSequence(signature.Bytes)
	if !ok {
		return nil, nil
	}
	plain = make([]byte, 2*w)
	for i := 0; i < 2; i++ {
		var scalar *big.Int
		if !pair.read(&scalar) || scalar.Sign() <= 0 || scalar.BitLen() > 8*w {
			return nil, nil
		}
		scalar.FillBytes(plain[i*w : (i+1)*w])
	}
	if len(pair) != 0 {
		return nil, nil
	}
	if request {
		return tbs.FullBytes, plain
	}
	fields := derFields(tbs.Bytes)
	version, ok := fields.take(160)
	if !ok || !bytes.Equal(version.Bytes, []byte{2, 1, 2}) {
		return nil, nil
	}
	var serial *big.Int
	if !fields.read(&serial) || serial.Sign() < 0 || serial.BitLen() > 160 {
		return nil, nil
	}
	inner, ok := fields.take(48)
	if !ok || !bytes.Equal(inner.Bytes, alg.Bytes) {
		return nil, nil
	}
	return tbs.FullBytes, plain
}

func readTrustProfile(der []byte, now time.Time) *trustProfile {
	if len(der) == 0 || len(der) > 8192 {
		return nil
	}
	body, signature := rawCertificateSignature(der)
	fields, ok := dlmsSequence(body)
	if !ok {
		return nil
	}
	for _, tag := range []byte{160, 2, 48} {
		if _, ok := fields.take(tag); !ok {
			return nil
		}
	}
	issuer, ok := fields.take(48)
	if !ok || len(issuer.Bytes) == 0 {
		return nil
	}
	validity, ok := fields.take(48)
	if !ok {
		return nil
	}
	times := derFields(validity.Bytes)
	var start, end time.Time
	if !times.read(&start) || !times.read(&end) || len(times) != 0 {
		return nil
	}
	subject, ok := fields.take(48)
	if !ok || len(subject.Bytes) == 0 {
		return nil
	}
	spki, ok := fields.take(48)
	if !ok {
		return nil
	}
	key := derFields(spki.Bytes)
	alg, ok := key.take(48)
	if !ok {
		return nil
	}
	ids := derFields(alg.Bytes)
	var algorithm, curve asn1.ObjectIdentifier
	if !ids.read(&algorithm) || algorithm.String() != "1.2.840.10045.2.1" || !ids.read(&curve) || len(ids) != 0 {
		return nil
	}
	w := 32
	switch curve.String() {
	case "1.2.840.10045.3.1.7":
	case "1.3.132.0.34":
		w = 48
	default:
		return nil
	}
	var bits asn1.BitString
	if !key.read(&bits) || len(key) != 0 || bits.BitLength != 8*(1+2*w) || bits.Bytes[0] != 4 {
		return nil
	}
	q := &verificationPoint{new(big.Int).SetBytes(bits.Bytes[1 : 1+w]), new(big.Int).SetBytes(bits.Bytes[1+w:])}
	if !validPoint(w, q) {
		return nil
	}
	cert := &trustProfile{issuer: issuer.Bytes, subject: subject.Bytes, key: q, width: w, tbs: body, signature: signature, limit: 65535, current: !now.Before(start) && !now.After(end)}
	wrapper, ok := fields.take(163)
	if !ok || len(fields) != 0 || !cert.extensions(wrapper.Bytes) {
		return nil
	}
	return cert
}

func (c *trustProfile) issuedBy(parent *trustProfile) bool {
	return bytes.Equal(c.issuer, parent.subject) && verifyDLMSData(parent.key, parent.width, c.tbs, c.signature)
}

// AcceptCertificate checks a DLMS DER certificate. A non-nil pin selects direct trust.
// The bits argument selects the expected end-entity curve size (256 or 384).
// All inputs are borrowed DER encodings. Intermediates are issuer candidates.
// Only explicitly supplied roots may terminate an issuer chain.
// Malformed, expired or untrusted certificates return false.
func AcceptCertificate(der []byte, bits int, pin []byte, roots, intermediates [][]byte) bool {
	now := time.Now()
	leaf := readTrustProfile(der, now)
	if leaf == nil || !leaf.current || bits != 256 && bits != 384 {
		return false
	}
	if leaf.ca {
		if pin != nil || leaf.usage&4 == 0 || bytes.Equal(leaf.subject, leaf.issuer) {
			return false
		}
		leaf.depth = 1
	} else if leaf.width*8 != bits || !trustTitle(leaf.subject) || leaf.usage == 0 || leaf.usage & ^0x88 != 0 {
		return false
	}
	if pin != nil {
		return bytes.Equal(der, pin)
	}
	var parents []*trustProfile
	for kind, list := range [][][]byte{roots, intermediates} {
		for _, raw := range list {
			ca := readTrustProfile(raw, now)
			if ca == nil {
				return false
			}
			if ca.ca && ca.current && ca.usage&4 != 0 {
				ca.anchor = kind == 0
				parents = append(parents, ca)
			}
		}
	}
	queue := []*trustProfile{leaf}
	for len(queue) > 0 {
		child := queue[0]
		queue = queue[1:]
		for _, parent := range parents {
			if parent.visited || parent.limit < child.depth || !child.issuedBy(parent) {
				continue
			}
			parent.visited = true
			if parent.anchor {
				if parent.issuedBy(parent) {
					return true
				}
			} else if child.depth < 16 {
				parent.depth = child.depth + 1
				queue = append(queue, parent)
			}
		}
	}
	return false
}
