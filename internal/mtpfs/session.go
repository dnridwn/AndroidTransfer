package mtpfs

import (
	"AndroidTransfer/internal/fs"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/progress"
	"cmp"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	lib "github.com/ganeshrvel/go-mtpfs/mtp"
)

type Session struct {
	d                 *lib.Device
	device            mtp.Device
	selectedStorageID uint32
	mu                sync.Mutex
}

func NewSession(d *lib.Device) (mtp.Session, error) {
	sess := &Session{d: d}
	sess.Open()

	var info lib.DeviceInfo
	if err := d.GetDeviceInfo(&info); err != nil {
		sess.Close()
		return nil, err
	}

	var storageIDs lib.Uint32Array
	if err := d.GetStorageIDs(&storageIDs); err != nil {
		sess.Close()
		return nil, err
	}

	if len(storageIDs.Values) == 0 {
		sess.Close()
		return nil, errors.New("no storage found in device")
	}

	storages := []mtp.Storage{}
	for _, storageID := range storageIDs.Values {
		var storageInfo lib.StorageInfo
		if err := d.GetStorageInfo(storageID, &storageInfo); err != nil {
			sess.Close()
			return nil, err
		}

		storages = append(storages, mtp.Storage{
			ID:   storageID,
			Name: storageInfo.StorageDescription,
		})
	}

	sess.device = mtp.Device{
		SerialNumber: info.SerialNumber,
		Name:         info.Model,
		Storages:     storages,
	}
	return sess, nil
}

func (s *Session) Open() error {
	_ = s.d.Open()
	_ = s.d.OpenSession()
	return nil
}

func (s *Session) Close() error {
	_ = s.d.CloseSession()
	_ = s.d.Close()
	return nil
}

func (s *Session) Device() mtp.Device {
	return s.device
}

func (s *Session) Storage() (mtp.Storage, error) {
	if len(s.device.Storages) > 0 {
		for _, storage := range s.device.Storages {
			if storage.ID == s.selectedStorageID {
				return storage, nil
			}
		}
	}

	return mtp.Storage{}, errors.New("no storage selected")
}

func (s *Session) SelectStorage(storageID uint32) error {
	s.selectedStorageID = storageID
	return nil
}

func (s *Session) ListDir(parentID uint32) ([]mtp.FileObject, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if parentID == 0 {
		parentID = lib.GOH_ROOT_PARENT
	}

	var ids lib.Uint32Array
	if err := s.d.GetObjectHandles(s.selectedStorageID, lib.GOH_ALL_ASSOCS, parentID, &ids); err != nil {
		return nil, err
	}

	objects := []mtp.FileObject{}
	for _, id := range ids.Values {
		var info lib.ObjectInfo
		if err := s.d.GetObjectInfo(id, &info); err != nil {
			return nil, err
		}

		size := uint64(info.CompressedSize)
		if size == math.MaxUint32 {
			var realSize lib.Uint64Value
			if err := s.d.GetObjectPropValue(id, lib.OPC_ObjectSize, &realSize); err != nil {
				return nil, err
			}
			size = realSize.Value
		}

		objects = append(objects, mtp.FileObject{
			ID:               id,
			Name:             info.Filename,
			Format:           getFormat(info.ObjectFormat),
			Size:             size,
			ModificationDate: info.ModificationDate,
		})
	}

	slices.SortFunc(objects, func(a, b mtp.FileObject) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return objects, nil
}

func (s *Session) DeleteObject(objectID uint32) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var req, rep lib.Container
	req.Code = lib.OC_DeleteObject
	req.Param = []uint32{objectID, 0}
	return s.d.RunTransaction(&req, &rep, nil, nil, 0, lib.EmptyProgressFunc)
}

func (s *Session) Upload(parentID uint32, files []*fs.FileTree, p *progress.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.upload(parentID, files, p)
}

func (s *Session) upload(parentID uint32, files []*fs.FileTree, p *progress.Progress) error {
	for _, file := range files {
		format := uint16(lib.OFC_Undefined)
		if file.IsDir {
			format = lib.OFC_Association
		}

		_, _, id, err := s.d.SendObjectInfo(s.selectedStorageID, parentID, &lib.ObjectInfo{
			Filename:         filepath.Base(file.Name),
			CompressedSize:   uint32(min(file.Size, math.MaxUint32)),
			ObjectFormat:     format,
			ModificationDate: file.ModTime,
		})
		if err != nil {
			return err
		}

		if !file.IsDir {
			if err := s.d.SendObject(file.Reference(), file.Size, func(sent int64) error {
				p.Update(uint64(sent))
				return nil
			}); err != nil {
				return err
			}
			p.Finish()
			continue
		}

		if len(file.Subs) > 0 {
			if err := s.upload(id, file.Subs, p); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *Session) scan(ids []uint32, totalFiles, totalSize *uint64) error {
	for _, id := range ids {
		var info lib.ObjectInfo
		if err := s.d.GetObjectInfo(id, &info); err != nil {
			return err
		}

		if info.ObjectFormat == lib.OFC_Association {
			subIDs := lib.Uint32Array{}
			if err := s.d.GetObjectHandles(s.selectedStorageID, lib.GOH_ALL_ASSOCS, id, &subIDs); err != nil {
				return err
			}

			if len(subIDs.Values) > 0 {
				if err := s.scan(subIDs.Values, totalFiles, totalSize); err != nil {
					return err
				}
			}

			continue
		}

		size := uint64(info.CompressedSize)
		if size == math.MaxUint32 {
			var realSize lib.Uint64Value
			if err := s.d.GetObjectPropValue(id, lib.OPC_ObjectSize, &realSize); err != nil {
				return err
			}
			size = realSize.Value
		}

		*totalFiles += 1
		*totalSize += size
	}

	return nil
}

func (s *Session) Download(dest string, ids []uint32, p *progress.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var totalFiles, totalSize uint64
	if err := s.scan(ids, &totalFiles, &totalSize); err != nil {
		return err
	}
	p.SetTotal(totalFiles, totalSize)

	return s.download(dest, ids, p)
}

func (s *Session) download(dest string, ids []uint32, p *progress.Progress) error {
	for _, id := range ids {
		var info lib.ObjectInfo
		if err := s.d.GetObjectInfo(id, &info); err != nil {
			return err
		}

		destFullPath := filepath.Join(dest, info.Filename)
		if info.ObjectFormat == lib.OFC_Association {
			if err := os.MkdirAll(destFullPath, 0o755); err != nil {
				return err
			}

			subIDs := lib.Uint32Array{}
			if err := s.d.GetObjectHandles(s.selectedStorageID, lib.GOH_ALL_ASSOCS, id, &subIDs); err != nil {
				return err
			}

			if len(subIDs.Values) > 0 {
				if err := s.download(destFullPath, subIDs.Values, p); err != nil {
					return err
				}
			}

			continue
		}

		file, err := os.Create(destFullPath)
		if err != nil {
			return err
		}
		defer func() {
			file.Close()
		}()

		if err := s.d.GetObject(id, file, func(sent int64) error {
			p.Update(uint64(sent))
			return nil
		}); err != nil {
			return err
		}

		p.Finish()
	}

	return nil
}
