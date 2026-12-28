package services

import (
	"AndroidTransfer/internal/handler"
	"AndroidTransfer/internal/mtp"
	"AndroidTransfer/internal/ui/dialogs"
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type MTPService struct {
	ctx                  context.Context
	findDeviceHandler    *handler.FindDeviceHandler
	listDirHandler       *handler.ListDirHandler
	uploadObjectsHandler *handler.UploadObjectsHandler
	selectSourcesDialog  *dialogs.SelectSourcesDialog
	progressDialog       *dialogs.ProgressDialog
}

func NewMTPService(findDeviceHandler *handler.FindDeviceHandler, listDirHandler *handler.ListDirHandler, uploadObjectsHandler *handler.UploadObjectsHandler, selectSourcesDialog *dialogs.SelectSourcesDialog, progressDialog *dialogs.ProgressDialog) *MTPService {
	return &MTPService{
		findDeviceHandler:    findDeviceHandler,
		listDirHandler:       listDirHandler,
		uploadObjectsHandler: uploadObjectsHandler,
		selectSourcesDialog:  selectSourcesDialog,
		progressDialog:       progressDialog,
	}
}

func (s *MTPService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.ctx = ctx
	return nil
}

func (s *MTPService) FindDevice() (mtp.Device, mtp.Storage, error) {
	return s.findDeviceHandler.Exec()
}

func (s *MTPService) ListDir(parentID uint32) ([]mtp.FileObject, error) {
	return s.listDirHandler.Exec(parentID)
}

func (s *MTPService) Upload(parentID uint32) error {
	sources, err := s.selectSourcesDialog.Select()
	if err != nil {
		return err
	}

	s.progressDialog.Show()
	s.uploadObjectsHandler.Exec(parentID, sources)
	s.progressDialog.Hide()
	return nil
}
