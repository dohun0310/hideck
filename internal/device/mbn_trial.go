package device

import (
	"context"
	"errors"
	"fmt"

	"github.com/yibaiba/hideck/internal/backend"
	"github.com/yibaiba/hideck/internal/mbn"
)

func (s *mbnDeviceSession) Prepare(ctx context.Context, request mbn.Request) error {
	t := s.pool.policyTransitionFor(s.owner.DeviceID)
	t.Lock()
	defer t.Unlock()
	if err := s.validateLocked(); err != nil {
		return err
	}
	if request.Kind == "import" {
		return nil
	}
	s.goal = request.Goal
	if request.Goal == "ims" && (!request.AllowNativeIMS || !IsNativeVoLTEMode(s.worker.Config.PhoneMode)) {
		return errors.New("native IMS trial requires VoLTE mode and explicit authorization")
	}
	if request.Goal == "data" && (!request.AllowData || s.probe == nil || s.worker.NetworkController() == nil) {
		return errors.New("cellular data verification not authorized or no data interface")
	}
	class, err := ClassifyWorkerLebaraUK(s.worker)
	if err != nil {
		return err
	}
	if shouldSuppressCellularRadio(s.worker.Config) || class.IsLebara || class.BlocksVoWiFi() {
		return errors.New("current flight/carrier radio lock forbids restart and registration; adjust device mode explicitly first, MBN operations will not unlock it")
	}
	if err := s.pool.StopSoftwareIMS(s.owner.DeviceID); err != nil {
		return err
	}
	if err := s.pool.stopModemVoice(s.owner.DeviceID); err != nil {
		return err
	}
	if s.pool.volteCtl != nil {
		s.pool.stopNativeVoLTE(s.owner.DeviceID, "mbn_operation")
	}
	if network := s.worker.NetworkController(); network != nil && network.IsConnected() {
		return s.worker.StopNetwork()
	}
	return nil
}

func (s *mbnDeviceSession) Registration(ctx context.Context) (mbn.Registration, error) {
	t := s.pool.policyTransitionFor(s.owner.DeviceID)
	t.Lock()
	defer t.Unlock()
	if err := s.validateLocked(); err != nil {
		return mbn.Registration{}, err
	}
	w := s.worker
	class, err := ClassifyWorkerLebaraUK(w)
	if err != nil {
		return mbn.Registration{}, err
	}
	if shouldSuppressCellularRadio(w.Config) || class.IsLebara || class.BlocksVoWiFi() {
		return mbn.Registration{}, errors.New("flight/carrier radio policy forbids registration trial; radio policy not changed")
	}
	if controller, ok := w.Backend.(backend.OperatingModeController); ok {
		mode, err := controller.GetOperatingMode(ctx)
		if err != nil {
			return mbn.Registration{}, err
		}
		if mode != backend.ModeOnline {
			if err := controller.SetOperatingMode(ctx, backend.ModeOnline); err != nil {
				return mbn.Registration{}, err
			}
		}
	}
	serving, err := w.Backend.GetServingSystem(ctx)
	if err != nil {
		return mbn.Registration{}, err
	}
	if serving == nil {
		return mbn.Registration{}, errors.New("no registration status returned")
	}
	r := mbn.Registration{Registered: serving.RegStatus == 1 || serving.RegStatus == 5, Attached: serving.PSAttached, PLMN: fmt.Sprintf("%03d%02d", serving.MCC, serving.MNC)}
	if s.goal == "ims" {
		if s.imsWorker != w {
			if err := s.pool.EnsureIMSClients(ctx, w.ID); err != nil {
				return r, err
			}
			if err := s.pool.SetNativeIMS(ctx, w.ID, true); err != nil {
				return r, err
			}
			s.imsWorker = w
		}
		status, err := s.pool.IMSAStatus(ctx, w.ID)
		if err != nil {
			return r, err
		}
		r.IMS = status.Registered
	}
	return r, nil
}

func (s *mbnDeviceSession) Probe(ctx context.Context, target string) error {
	t := s.pool.policyTransitionFor(s.owner.DeviceID)
	t.Lock()
	defer t.Unlock()
	if err := s.validateLocked(); err != nil {
		return err
	}
	if s.probe == nil || s.goal != "data" {
		return errors.New("data probe not authorized")
	}
	network := s.worker.NetworkController()
	if network == nil {
		return errors.New("no data interface available")
	}
	if !network.IsConnected() {
		if err := network.Connect(); err != nil {
			return err
		}
	}
	if s.worker.Config.Interface == "" {
		return errors.New("cannot determine cellular data interface, refusing to verify over host default network")
	}
	return s.probe(ctx, s.worker.Config.Interface, target)
}
