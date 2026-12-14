package objects

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Gurux/gxdlms-go/enums"
	"github.com/Gurux/gxdlms-go/internal"
)

type imageCheckpoint struct {
	Identifier      []byte
	Size, BlockSize uint32
	Bits            []bool
	Status          enums.ImageTransferStatus
}
type imageStorage struct {
	owner            *GXDLMSImageTransfer
	directory        string
	maximum          uint32
	verify, activate func(string, uint32) bool
	state            imageCheckpoint
}

// ConfigureStorage enables bounded image staging and durable block progress.
// A verifier and installer are required for methods 3 and 4 respectively.
func (g *GXDLMSImageTransfer) ConfigureStorage(directory string, maximum uint32, verify, activate func(string, uint32) bool) error {
	if maximum == 0 || maximum > 0x7fffffff {
		return fmt.Errorf("invalid image capacity")
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(absolute, 0700); err != nil {
		return err
	}
	store := &imageStorage{owner: g, directory: absolute, maximum: maximum, verify: verify, activate: activate}
	name := filepath.Join(absolute, "transfer.json")
	info, err := os.Stat(name)
	if err == nil {
		if info.Size() > int64(maximum)*6+4096 {
			return fmt.Errorf("invalid image checkpoint size")
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &store.state); err != nil {
			return err
		}
		v := store.state
		if v.Size == 0 || v.Size > maximum || v.BlockSize == 0 || v.BlockSize > maximum || len(v.Identifier) == 0 || len(v.Identifier) > 255 || len(v.Bits) > 65536 || uint64(len(v.Bits)) != (uint64(v.Size)+uint64(v.BlockSize)-1)/uint64(v.BlockSize) || v.Status < 1 || v.Status > 7 {
			return fmt.Errorf("invalid image checkpoint")
		}
		image, err := os.Stat(filepath.Join(absolute, "image.bin"))
		if err != nil || !image.Mode().IsRegular() || image.Size() != int64(v.Size) {
			return fmt.Errorf("invalid staged image")
		}
		g.ImageBlockSize = v.BlockSize
		store.sync()
	} else if !os.IsNotExist(err) {
		return err
	}
	g.storage = store
	return nil
}
func (s *imageStorage) sync() {
	o := s.owner
	o.ImageTransferStatus = s.state.Status
	var bits strings.Builder
	first := uint32(len(s.state.Bits))
	for i, bit := range s.state.Bits {
		if bit {
			bits.WriteByte('1')
		} else {
			bits.WriteByte('0')
			if first == uint32(len(s.state.Bits)) {
				first = uint32(i)
			}
		}
	}
	o.ImageTransferredBlocksStatus = bits.String()
	o.ImageFirstNotTransferredBlockNum = first
	o.ImageActivateInfo = []GXDLMSImageActivateInfo{{Identification: append([]byte(nil), s.state.Identifier...), Size: s.state.Size}}
}
func (s *imageStorage) save() error {
	s.sync()
	data, err := json.Marshal(s.state)
	if err != nil {
		return err
	}
	path := filepath.Join(s.directory, "transfer.json")
	f, err := os.OpenFile(path+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeError := f.Close()
	if err != nil {
		return err
	}
	if closeError != nil {
		return closeError
	}
	return os.Rename(path+".tmp", path)
}
func (s *imageStorage) invoke(e *internal.ValueEventArgs) error {
	o := s.owner
	if !o.ImageTransferEnabled {
		return fmt.Errorf("image transfer is disabled")
	}
	image := filepath.Join(s.directory, "image.bin")
	switch e.Index {
	case 1:
		parameters, err := cosemStructure(e.Parameters, 2)
		if err != nil {
			return err
		}
		identifier, err := cosemBytes(parameters[0])
		if err != nil || len(identifier) == 0 || len(identifier) > 255 {
			return fmt.Errorf("invalid image identifier")
		}
		size, err := cosemUint(parameters[1], 32)
		if err != nil || size == 0 || size > uint64(s.maximum) || o.ImageBlockSize == 0 || o.ImageBlockSize > s.maximum {
			return fmt.Errorf("invalid image size")
		}
		blocks := (size + uint64(o.ImageBlockSize) - 1) / uint64(o.ImageBlockSize)
		if blocks > 65536 {
			return fmt.Errorf("too many image blocks")
		}
		if !bytes.Equal(identifier, s.state.Identifier) || uint32(size) != s.state.Size {
			f, err := os.OpenFile(image, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0600)
			if err != nil {
				return err
			}
			err = f.Truncate(int64(size))
			if err == nil {
				err = f.Sync()
			}
			closeError := f.Close()
			if err != nil {
				return err
			}
			if closeError != nil {
				return closeError
			}
			s.state = imageCheckpoint{Identifier: identifier, Size: uint32(size), BlockSize: o.ImageBlockSize, Bits: make([]bool, int(blocks))}
		} else if s.state.BlockSize != o.ImageBlockSize {
			return fmt.Errorf("image block size changed")
		}
		s.state.Status = enums.ImageTransferStatusTransferInitiated
		return s.save()
	case 2:
		parameters, err := cosemStructure(e.Parameters, 2)
		if err != nil {
			return err
		}
		index, err := cosemUint(parameters[0], 32)
		if err != nil || index >= uint64(len(s.state.Bits)) || s.state.Status != enums.ImageTransferStatusTransferInitiated {
			return fmt.Errorf("invalid image block index")
		}
		data, err := cosemBytes(parameters[1])
		if err != nil {
			return err
		}
		offset := index * uint64(s.state.BlockSize)
		expected := min(uint64(s.state.BlockSize), uint64(s.state.Size)-offset)
		if uint64(len(data)) != expected {
			return fmt.Errorf("invalid image block length")
		}
		f, err := os.OpenFile(image, os.O_RDWR, 0600)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		if s.state.Bits[index] {
			existing := make([]byte, len(data))
			if _, err = f.ReadAt(existing, int64(offset)); err != nil {
				return err
			}
			if !bytes.Equal(existing, data) {
				return fmt.Errorf("conflicting duplicate image block")
			}
		} else {
			if _, err = f.WriteAt(data, int64(offset)); err != nil {
				return err
			}
			if err = f.Sync(); err != nil {
				return err
			}
		}
		s.state.Bits[index] = true
		return s.save()
	case 3:
		if len(s.state.Bits) == 0 || s.verify == nil {
			return fmt.Errorf("image is not ready or verifier is missing")
		}
		for _, bit := range s.state.Bits {
			if !bit {
				return fmt.Errorf("image is incomplete")
			}
		}
		s.state.Status = enums.ImageTransferStatusVerificationInitiated
		if err := s.save(); err != nil {
			return err
		}
		valid := s.verify(image, s.state.Size)
		s.state.Status = enums.ImageTransferStatusVerificationFailed
		if valid {
			s.state.Status = enums.ImageTransferStatusVerificationSuccessful
		}
		if err := s.save(); err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("image verification failed")
		}
		return nil
	case 4:
		if s.state.Status != enums.ImageTransferStatusVerificationSuccessful || s.activate == nil {
			return fmt.Errorf("image is unverified or installer is missing")
		}
		s.state.Status = enums.ImageTransferStatusActivationInitiated
		if err := s.save(); err != nil {
			return err
		}
		valid := s.activate(image, s.state.Size)
		s.state.Status = enums.ImageTransferStatusActivationFailed
		if valid {
			s.state.Status = enums.ImageTransferStatusActivationSuccessful
		}
		if err := s.save(); err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("image activation failed")
		}
		return nil
	default:
		return fmt.Errorf("invalid image method")
	}
}
