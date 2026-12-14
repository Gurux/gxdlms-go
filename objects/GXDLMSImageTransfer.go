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

package objects

import (
	"errors"

	"github.com/Gurux/gxdlms-go/dlmserrors"
	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
	"github.com/Gurux/gxdlms-go/internal/helpers"
	"github.com/Gurux/gxdlms-go/settings"
	"github.com/Gurux/gxdlms-go/types"
)

// GXDLMSImageTransfer models the COSEM scheduling or network interface.
type GXDLMSImageTransfer struct {
	storage *imageStorage
	GXDLMSObject

	// ImageBlockSize stores the image block size protocol value.
	ImageBlockSize uint32
	// ImageTransferredBlocksStatus stores the image transferred blocks status protocol value.
	ImageTransferredBlocksStatus string
	// ImageFirstNotTransferredBlockNum stores the image first not transferred block num protocol value.
	ImageFirstNotTransferredBlockNum uint32
	// ImageTransferEnabled stores the image transfer enabled protocol value.
	ImageTransferEnabled bool
	// ImageTransferStatus stores the image transfer status protocol value.
	ImageTransferStatus enums.ImageTransferStatus
	// ImageActivateInfo stores the image activate info protocol value.
	ImageActivateInfo []GXDLMSImageActivateInfo
}

// Base returns the base GXDLMSObject of the object.
func (g *GXDLMSImageTransfer) Base() *GXDLMSObject {
	return &g.GXDLMSObject
}

// Invoke invokes object methods.
func (g *GXDLMSImageTransfer) invoke(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	if g.storage == nil {
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
	if err := g.storage.invoke(e); err != nil {
		e.Error = enums.ErrorCodeReadWriteDenied
	}
	return nil, nil
}

// GetAttributeIndexToRead returns collection of attributes to read.
func (g *GXDLMSImageTransfer) GetAttributeIndexToRead(all bool) []int {
	var attributes []int
	if all || g.LogicalName() == "" {
		attributes = append(attributes, 1)
	}
	if all || !g.IsRead(2) {
		attributes = append(attributes, 2)
	}
	attributes = append(attributes, 3)
	attributes = append(attributes, 4)
	if all || !g.IsRead(5) {
		attributes = append(attributes, 5)
	}
	attributes = append(attributes, 6)
	attributes = append(attributes, 7)
	return attributes
}

// GetNames returns names of attribute indexes.
func (g *GXDLMSImageTransfer) GetNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditImageTransferAttributeLogicalName", "AuditImageTransferAttributeImageBlockSize", "AuditImageTransferAttributeImageTransferredBlocksStatus", "AuditImageTransferAttributeImageFirstNotTransferredBlockNumber", "AuditImageTransferAttributeImageTransferEnabled", "AuditImageTransferAttributeImageTransferStatus", "AuditImageTransferAttributeImageActivateInfo")
}

// GetMethodNames returns names of method indexes.
func (g *GXDLMSImageTransfer) GetMethodNames() []string {
	return cosemNames(&g.GXDLMSObject, "AuditImageTransferMethodImagetransferinitiate", "AuditImageTransferMethodImageblocktransfer", "AuditImageTransferMethodImageverify", "AuditImageTransferMethodImageactivate")
}

// GetAttributeCount returns amount of attributes.
func (g *GXDLMSImageTransfer) GetAttributeCount() int {
	return 7
}

// GetMethodCount returns amount of methods.
func (g *GXDLMSImageTransfer) GetMethodCount() int {
	return 4
}

// GetDataType returns data type of selected attribute index.
func (g *GXDLMSImageTransfer) GetDataType(index int) (enums.DataType, error) {
	switch index {
	case 1:
		return enums.DataTypeOctetString, nil
	case 2:
		return enums.DataTypeUint32, nil
	case 3:
		return enums.DataTypeBitString, nil
	case 4:
		return enums.DataTypeUint32, nil
	case 5:
		return enums.DataTypeBoolean, nil
	case 6:
		return enums.DataTypeEnum, nil
	case 7:
		return enums.DataTypeArray, nil
	default:
		return 0, dlmserrors.ErrInvalidAttributeIndex
	}
}

// GetValue returns value of given attribute.
func (g *GXDLMSImageTransfer) GetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (any, error) {
	switch e.Index {
	case 1:
		return helpers.LogicalNameToBytes(g.LogicalName())
	case 2:
		return g.ImageBlockSize, nil
	case 3:
		return g.ImageTransferredBlocksStatus, nil
	case 4:
		return g.ImageFirstNotTransferredBlockNum, nil
	case 5:
		return g.ImageTransferEnabled, nil
	case 6:
		return uint8(g.ImageTransferStatus), nil
	case 7:
		return g.getImageActivateInfo(settings)
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return nil, nil
	}
}

// SetValue sets value of given attribute.
func (g *GXDLMSImageTransfer) SetValue(settings *settings.GXDLMSSettings, e *internal.ValueEventArgs) (retErr error) {
	defer func() {
		if retErr != nil && e.Error == 0 {
			e.Error = enums.ErrorCodeUnmatchedType
		}
	}()
	if e.Index == 1 {
		return cosemSetLogicalName(&g.GXDLMSObject, e)
	}
	var err error
	switch e.Index {
	case 2, 4:
		var n uint64
		n, err = cosemUint(e.Value, 32)
		if err == nil {
			if e.Index == 2 {
				g.ImageBlockSize = uint32(n)
			} else {
				g.ImageFirstNotTransferredBlockNum = uint32(n)
			}
		}
	case 3:
		switch v := e.Value.(type) {
		case string:
			for _, b := range v {
				if b != '0' && b != '1' {
					err = errLPWANInvalidValue
					break
				}
			}
			if err == nil {
				g.ImageTransferredBlocksStatus = v
			}
		case types.GXBitString:
			g.ImageTransferredBlocksStatus = v.String()
		case *types.GXBitString:
			if v == nil {
				err = errLPWANInvalidValue
			} else {
				g.ImageTransferredBlocksStatus = v.String()
			}
		default:
			err = errLPWANInvalidValue
		}
	case 5:
		var v bool
		v, err = lpwanDecode[bool](e.Value)
		if err == nil {
			g.ImageTransferEnabled = v
		}
	case 6:
		var n uint64
		n, err = cosemUint(e.Value, 8)
		if err == nil {
			g.ImageTransferStatus = enums.ImageTransferStatus(n)
		}
	case 7:
		var rows []any
		rows, err = cosemArray(e.Value)
		items := make([]GXDLMSImageActivateInfo, 0, len(rows))
		if err == nil {
			for _, row := range rows {
				a, x := cosemStructure(row, 3)
				if x != nil {
					err = x
					break
				}
				size, x := cosemUint(a[0], 32)
				if x != nil {
					err = x
					break
				}
				id, x := cosemBytes(a[1])
				if x != nil {
					err = x
					break
				}
				sig, x := cosemBytes(a[2])
				if x != nil {
					err = x
					break
				}
				items = append(items, GXDLMSImageActivateInfo{Size: uint32(size), Identification: id, Signature: sig})
			}
			if err == nil {
				g.ImageActivateInfo = items
			}
		}
	default:
		e.Error = enums.ErrorCodeReadWriteDenied
		return dlmserrors.ErrInvalidAttributeIndex
	}
	if err != nil {
		e.Error = enums.ErrorCodeUnmatchedType
	}
	return err
}

// Load loads object content from XML.
func (g *GXDLMSImageTransfer) Load(reader *GXXmlReader) error {
	var err error
	if g.ImageBlockSize, err = reader.ReadElementContentAsUInt32("ImageBlockSize", 0); err != nil {
		return err
	}
	if g.ImageTransferredBlocksStatus, err = reader.ReadElementContentAsString("ImageTransferredBlocksStatus", ""); err != nil {
		return err
	}
	if g.ImageFirstNotTransferredBlockNum, err = reader.ReadElementContentAsUInt32("ImageFirstNotTransferredBlockNumber", 0); err != nil {
		return err
	}
	if v, err := reader.ReadElementContentAsBool("ImageTransferEnabled", false); err != nil {
		return err
	} else {
		g.ImageTransferEnabled = v
	}
	if v, err := reader.ReadElementContentAsInt("ImageTransferStatus", 0); err != nil {
		return err
	} else {
		g.ImageTransferStatus = enums.ImageTransferStatus(v)
	}

	items := make([]GXDLMSImageActivateInfo, 0)
	ok, err := reader.IsStartElementNamed("ImageActivateInfo", true)
	if err != nil {
		return err
	}
	if ok {
		for {
			ok, err = reader.IsStartElementNamed("Item", true)
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			item := GXDLMSImageActivateInfo{}
			if item.Size, err = reader.ReadElementContentAsUInt32("Size", 0); err != nil {
				return err
			}
			if v, err := reader.ReadElementContentAsString("Identification", ""); err != nil {
				return err
			} else {
				item.Identification = types.HexToBytes(v)
			}
			if v, err := reader.ReadElementContentAsString("Signature", ""); err != nil {
				return err
			} else {
				item.Signature = types.HexToBytes(v)
			}
			items = append(items, item)
		}
		if err := reader.ReadEndElement("ImageActivateInfo"); err != nil {
			return err
		}
	}
	g.ImageActivateInfo = items
	return nil
}

// Save saves object content to XML.
func (g *GXDLMSImageTransfer) Save(writer *GXXmlWriter) error {
	if err := writer.WriteElementString("ImageBlockSize", g.ImageBlockSize); err != nil {
		return err
	}
	if err := writer.WriteElementString("ImageTransferredBlocksStatus", g.ImageTransferredBlocksStatus); err != nil {
		return err
	}
	if err := writer.WriteElementString("ImageFirstNotTransferredBlockNumber", g.ImageFirstNotTransferredBlockNum); err != nil {
		return err
	}
	if err := writer.WriteElementString("ImageTransferEnabled", g.ImageTransferEnabled); err != nil {
		return err
	}
	if err := writer.WriteElementString("ImageTransferStatus", int(g.ImageTransferStatus)); err != nil {
		return err
	}

	if err := writer.WriteStartElement("ImageActivateInfo"); err != nil {
		return err
	}
	for _, it := range g.ImageActivateInfo {
		if err := writer.WriteStartElement("Item"); err != nil {
			return err
		}
		if err := writer.WriteElementString("Size", it.Size); err != nil {
			return err
		}
		if err := writer.WriteElementString("Identification", types.ToHex(it.Identification, false)); err != nil {
			return err
		}
		if err := writer.WriteElementString("Signature", types.ToHex(it.Signature, false)); err != nil {
			return err
		}
		if err := writer.WriteEndElement(); err != nil {
			return err
		}
	}
	if err := writer.WriteEndElement(); err != nil {
		return err
	}
	return nil
}

// PostLoad handles actions after Load.
func (g *GXDLMSImageTransfer) PostLoad(reader *GXXmlReader) error {
	return nil
}

// GetValues returns attributes as an array.
func (g *GXDLMSImageTransfer) GetValues() []any {
	return []any{
		g.LogicalName(),
		g.ImageBlockSize,
		g.ImageTransferredBlocksStatus,
		g.ImageFirstNotTransferredBlockNum,
		g.ImageTransferEnabled,
		g.ImageTransferStatus,
		g.ImageActivateInfo,
	}
}

// ImageTransferInitiate starts image transfer procedure.
func (g *GXDLMSImageTransfer) ImageTransferInitiate(client IGXDLMSClient, imageIdentifier []byte, imageSize uint32) ([][]byte, error) {
	if g.ImageBlockSize == 0 {
		return nil, errors.New("invalid image block size")
	}
	if g.ImageBlockSize > uint32(client.Settings().MaxPduSize()) {
		return nil, errors.New("image block size is bigger than max PDU size")
	}
	params := types.GXStructure{imageIdentifier, imageSize}
	return client.Method(g, 1, params, enums.DataTypeStructure)
}

// ImageTransferInitiateByString starts image transfer using an ASCII identifier.
func (g *GXDLMSImageTransfer) ImageTransferInitiateByString(client IGXDLMSClient, imageIdentifier string, imageSize uint32) ([][]byte, error) {
	return g.ImageTransferInitiate(client, []byte(imageIdentifier), imageSize)
}

// GetImageBlocks splits image to transfer blocks using ImageBlockSize.
func (g *GXDLMSImageTransfer) GetImageBlocks(image []byte) ([][]byte, error) {
	if g.ImageBlockSize == 0 {
		return nil, errors.New("invalid image block size")
	}
	size := int(g.ImageBlockSize)
	cnt := len(image) / size
	if len(image)%size != 0 {
		cnt++
	}
	blocks := make([][]byte, 0, cnt)
	for pos := 0; pos < cnt; pos++ {
		start := pos * size
		end := start + size
		if end > len(image) {
			end = len(image)
		}
		part := make([]byte, end-start)
		copy(part, image[start:end])
		blocks = append(blocks, part)
	}
	return blocks, nil
}

// ImageBlockTransfer transfers image blocks from start index.
func (g *GXDLMSImageTransfer) ImageBlockTransfer(client IGXDLMSClient, image []byte) ([][]byte, int, error) {
	return g.ImageBlockTransferFromIndex(client, image, 0)
}

// ImageBlockTransferFromIndex transfers image blocks from a block index.
func (g *GXDLMSImageTransfer) ImageBlockTransferFromIndex(client IGXDLMSClient, image []byte, index int) ([][]byte, int, error) {
	blocks, err := g.GetImageBlocks(image)
	if err != nil {
		return nil, 0, err
	}
	imageBlockCount := len(blocks)
	if index < 0 || index >= imageBlockCount {
		return nil, imageBlockCount, errors.New("image start index is higher than image block count")
	}
	packets := make([][]byte, 0)
	for pos, block := range blocks {
		if pos < index {
			continue
		}
		params := types.GXStructure{uint32(pos), block}
		frames, err := client.Method(g, 2, params, enums.DataTypeStructure)
		if err != nil {
			return nil, imageBlockCount, err
		}
		packets = append(packets, frames...)
	}
	return packets, imageBlockCount, nil
}

// ImageBlockTransferByStatus transfers only missing blocks from a block-status bitstring.
func (g *GXDLMSImageTransfer) ImageBlockTransferByStatus(client IGXDLMSClient, image []byte, blocksStatus string) ([][]byte, int, error) {
	blocks, err := g.GetImageBlocks(image)
	if err != nil {
		return nil, 0, err
	}
	imageBlockCount := len(blocks)
	if len(blocksStatus) < imageBlockCount {
		return nil, imageBlockCount, errors.New("image block status is shorter than image block count")
	}
	packets := make([][]byte, 0)
	for pos, block := range blocks {
		if blocksStatus[pos] == '1' {
			continue
		}
		params := types.GXStructure{uint32(pos), block}
		frames, err := client.Method(g, 2, params, enums.DataTypeStructure)
		if err != nil {
			return nil, imageBlockCount, err
		}
		packets = append(packets, frames...)
	}
	return packets, imageBlockCount, nil
}

// ImageVerify verifies image in the meter.
func (g *GXDLMSImageTransfer) ImageVerify(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 3, int8(0), enums.DataTypeInt8)
}

// ImageActivate activates verified image in the meter.
func (g *GXDLMSImageTransfer) ImageActivate(client IGXDLMSClient) ([][]byte, error) {
	return client.Method(g, 4, int8(0), enums.DataTypeInt8)
}

func (g *GXDLMSImageTransfer) getImageActivateInfo(settings *settings.GXDLMSSettings) ([]byte, error) {
	data := types.NewGXByteBuffer()
	if err := data.SetUint8(uint8(enums.DataTypeArray)); err != nil {
		return nil, err
	}
	if g.ImageTransferStatus != enums.ImageTransferStatusVerificationSuccessful || g.ImageActivateInfo == nil {
		if err := types.SetObjectCount(0, data); err != nil {
			return nil, err
		}
		return data.Array(), nil
	}
	if err := types.SetObjectCount(len(g.ImageActivateInfo), data); err != nil {
		return nil, err
	}
	for _, it := range g.ImageActivateInfo {
		if err := data.SetUint8(uint8(enums.DataTypeStructure)); err != nil {
			return nil, err
		}
		if err := data.SetUint8(3); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeUint32, it.Size); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeOctetString, it.Identification); err != nil {
			return nil, err
		}
		if err := internal.SetData(settings, data, enums.DataTypeOctetString, it.Signature); err != nil {
			return nil, err
		}
	}
	return data.Array(), nil
}

// NewGXDLMSImageTransfer creates a new Image transfer object instance.
func NewGXDLMSImageTransfer(ln string, sn int16) (*GXDLMSImageTransfer, error) {
	if err := ValidateLogicalName(ln); err != nil {
		return nil, err
	}
	return &GXDLMSImageTransfer{
		GXDLMSObject: GXDLMSObject{
			objectType:  enums.ObjectTypeImageTransfer,
			logicalName: ln,
			ShortName:   sn,
		},
		ImageBlockSize:                   200,
		ImageFirstNotTransferredBlockNum: 0,
		ImageTransferEnabled:             true,
		ImageTransferStatus:              enums.ImageTransferStatusNotInitiated,
	}, nil
}

// Invoke validates image initiation/block parameters before executing the server state update.
func (g *GXDLMSImageTransfer) Invoke(s *settings.GXDLMSSettings, e *internal.ValueEventArgs) ([]byte, error) {
	copy := *e
	if e.Index == 1 || e.Index == 2 {
		a, err := cosemStructure(e.Parameters, 2)
		if err != nil {
			e.Error = enums.ErrorCodeUnmatchedType
			return nil, err
		}
		if e.Index == 1 {
			id, err := cosemBytes(a[0])
			if err != nil {
				return nil, err
			}
			size, err := cosemUint(a[1], 32)
			if err != nil {
				return nil, err
			}
			copy.Parameters = types.GXStructure{id, uint32(size)}
		} else {
			index, err := cosemUint(a[0], 32)
			if err != nil {
				return nil, err
			}
			data, err := cosemBytes(a[1])
			if err != nil {
				return nil, err
			}
			copy.Parameters = types.GXStructure{uint32(index), data}
		}
	}
	v, err := g.invoke(s, &copy)
	e.Error = copy.Error
	return v, err
}

// GetMaxSupportedVersion returns the highest implemented interface version.
func (g *GXDLMSImageTransfer) GetMaxSupportedVersion() int { return 0 }
