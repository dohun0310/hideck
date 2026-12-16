package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/yibaiba/hideck/internal/backend"
	"github.com/yibaiba/hideck/internal/config"
	"github.com/yibaiba/hideck/internal/db"
	"github.com/yibaiba/hideck/internal/device"
)

type smsDeviceInfo struct {
	id   string
	name string
}

// resolveSMSICCID 将 device_id 或 imsi 查询参数解析为唯一 ICCID。
func (s *Server) resolveSMSICCID(deviceID, imsi string) (string, int, string) {
	deviceID = strings.TrimSpace(deviceID)
	imsi = strings.TrimSpace(imsi)
	if deviceID == "" || deviceID == "all" {
		if imsi == "" {
			return "", http.StatusBadRequest, "Missing imsi parameter (required when device_id=all)"
		}
		iccid, err := db.ResolveICCIDForIMSI(imsi)
		if err != nil {
			status, message := smsIdentityHTTPError(err)
			return "", status, message
		}
		return iccid, 0, ""
	}
	if s.pool == nil {
		return "", http.StatusServiceUnavailable, "Device service is not ready"
	}
	iccid, err := s.pool.ResolveSMSICCID(deviceID)
	if err != nil {
		status, message := smsIdentityHTTPError(err)
		return "", status, message
	}
	return iccid, 0, ""
}

type smsWorkerMatch struct {
	matches         func(*device.Worker) bool
	notFoundMessage string
	conflictMessage string
}

func (s *Server) resolveSMSSendWorker(deviceID, imsi, iccid string) (*device.Worker, int, string) {
	deviceID = strings.TrimSpace(deviceID)
	imsi = strings.TrimSpace(imsi)
	iccidProvided := strings.TrimSpace(iccid) != ""
	iccid = db.CanonicalICCID(iccid)
	if iccidProvided && iccid == "" {
		return nil, http.StatusBadRequest, "Invalid iccid parameter"
	}
	if countSMSSelectors(deviceID, imsi, iccid) > 1 {
		return nil, http.StatusBadRequest, "Specify only one of device_id, imsi, and iccid"
	}
	if s.pool == nil {
		return nil, http.StatusServiceUnavailable, "Device service is not ready"
	}
	if deviceID != "" {
		worker := s.pool.GetWorker(deviceID)
		if worker == nil {
			return nil, http.StatusNotFound, "Device not found: " + deviceID
		}
		return worker, 0, ""
	}
	if imsi != "" {
		return uniqueSMSWorker(s.pool.GetAllWorkers(), smsWorkerMatch{
			matches:         func(worker *device.Worker) bool { return worker.GetIMSI() == imsi },
			notFoundMessage: "No device matches IMSI: " + imsi,
			conflictMessage: "Multiple online devices use the same IMSI; use iccid instead",
		})
	}
	if iccid != "" {
		return s.resolveSMSWorkerByICCID(iccid)
	}
	return uniqueSMSWorker(s.pool.GetAllWorkers(), smsWorkerMatch{
		matches:         func(*device.Worker) bool { return true },
		notFoundMessage: "No devices available",
		conflictMessage: "device_id, imsi, or iccid is required when multiple devices exist",
	})
}

func (s *Server) resolveSMSWorkerByICCID(iccid string) (*device.Worker, int, string) {
	var matched *device.Worker
	for _, worker := range s.pool.GetAllWorkers() {
		if worker == nil {
			continue
		}
		resolved, err := s.pool.ResolveSMSICCID(worker.ID)
		if err != nil {
			if smsWorkerMayOwnICCID(worker, iccid) {
				status, message := smsIdentityHTTPError(err)
				return nil, status, message
			}
			continue
		}
		if db.CanonicalICCID(resolved) != iccid {
			continue
		}
		if matched != nil {
			return nil, http.StatusConflict, "Multiple online devices use the same ICCID"
		}
		matched = worker
	}
	if matched == nil {
		return nil, http.StatusNotFound, "No online device matches ICCID: " + iccid
	}
	return matched, 0, ""
}

func smsWorkerMayOwnICCID(worker *device.Worker, iccid string) bool {
	status := worker.ProjectDeviceStatus()
	if db.CanonicalICCID(status.ICCID) == iccid {
		return true
	}
	if backend.NormalizeBackendMode(worker.Config.DeviceBackend) == backend.BackendPCSC || (worker.Backend != nil && worker.Backend.Mode() == backend.BackendPCSC) {
		status.IMEI = ""
	}
	stored, found, err := db.LookupSMSIdentityForDevice(db.SMSDeviceSelector{
		DeviceID: worker.ID, IMEI: status.IMEI,
	})
	// An ambiguous historical alias cannot prove ownership of the requested card.
	return err == nil && found && db.CanonicalICCID(stored.ICCID) == iccid
}

func countSMSSelectors(deviceID, imsi, iccid string) int {
	count := 0
	for _, value := range []string{deviceID, imsi, iccid} {
		if value != "" {
			count++
		}
	}
	return count
}

func uniqueSMSWorker(workers []*device.Worker, match smsWorkerMatch) (*device.Worker, int, string) {
	var matched *device.Worker
	for _, worker := range workers {
		if worker == nil || !match.matches(worker) {
			continue
		}
		if matched != nil {
			return nil, http.StatusConflict, match.conflictMessage
		}
		matched = worker
	}
	if matched == nil {
		return nil, http.StatusNotFound, match.notFoundMessage
	}
	return matched, 0, ""
}

func smsIdentityHTTPError(err error) (int, string) {
	switch {
	case errors.Is(err, device.ErrSMSIdentityConflict), errors.Is(err, db.ErrSMSIdentityConflict):
		return http.StatusConflict, "Device SMS identity conflict: " + err.Error()
	case errors.Is(err, device.ErrSMSIdentityTransitioning):
		return http.StatusConflict, "Device SIM identity is switching; try again later"
	case errors.Is(err, device.ErrSMSIdentityUnknown), errors.Is(err, db.ErrSMSIdentityUnknown):
		return http.StatusBadRequest, "SMS identity of this device is not ready"
	default:
		return http.StatusInternalServerError, "Failed to resolve device SMS identity: " + err.Error()
	}
}

func (s *Server) smsDeviceInfoByICCID() map[string]smsDeviceInfo {
	result := make(map[string]smsDeviceInfo)
	if s.pool == nil {
		return result
	}
	configured := config.ListDevices()
	seen := make(map[string]struct{}, len(configured))
	for _, cfg := range configured {
		seen[cfg.ID] = struct{}{}
		s.addSMSDeviceInfo(result, cfg.ID, cfg.Name)
	}
	for _, worker := range s.pool.GetAllWorkers() {
		if worker == nil {
			continue
		}
		if _, ok := seen[worker.ID]; ok {
			continue
		}
		s.addSMSDeviceInfo(result, worker.ID, worker.Config.Name)
	}
	return result
}

func (s *Server) addSMSDeviceInfo(result map[string]smsDeviceInfo, deviceID, name string) {
	iccid, err := s.pool.ResolveSMSICCID(deviceID)
	if err != nil || iccid == "" {
		return
	}
	if strings.TrimSpace(name) == "" {
		name = deviceID
	}
	result[iccid] = smsDeviceInfo{id: deviceID, name: name}
}
