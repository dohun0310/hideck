package mbn

import (
	"errors"
	"fmt"
)

// Validate against the saved live snapshot before stopping an existing service.
// Mutating paths still re-read their state immediately before writing.
func (s *Service) preflight(session Session, op *Operation) error {
	r, current := op.Request, op.Original
	switch r.Kind {
	case "apply":
		if !r.AutoSel && !hasProfile(current, r.Profile) && r.AssetID != "" {
			return s.validateImport(session.Owner(), r, current)
		}
		return validateApply(current, r.Profile, r.AutoSel, r.Version)
	case "import":
		return s.validateImport(session.Owner(), r, current)
	case "trial":
		if !current.AutoSel && current.Active() == "" {
			return errors.New("cannot confirm the original config; a trial that requires restore capability cannot start")
		}
		for _, name := range r.Candidates {
			if err := validateApply(current, name, false, ""); err != nil {
				return fmt.Errorf("candidate %q: %w", name, err)
			}
		}
	case "delete":
		return s.validateDelete(op)
	case "restore":
		previous, err := s.store.Operation(s.ctx, r.RestoreOperation)
		if err != nil {
			return err
		}
		if !sameOwner(previous.Original.Owner, session.Owner()) {
			return ErrOwnerChanged
		}
		return validateApply(current, previous.Original.Active(), previous.Original.AutoSel, "")
	}
	return nil
}

func validateApply(current Snapshot, name string, auto bool, version string) error {
	if !current.Capabilities.AutoSel || (!auto && !current.Capabilities.Select) {
		return errors.New("firmware does not declare the required MBN write capability")
	}
	if auto {
		return nil
	}
	for _, p := range current.Profiles {
		if p.Name != name {
			continue
		}
		if version != "" && p.Version != version {
			return errors.New("target MBN version does not match the pinned policy")
		}
		return nil
	}
	return errors.New("target config is not in the modem's current list")
}

func (s *Service) validateImport(owner Owner, r Request, current Snapshot) error {
	if !current.Capabilities.Add {
		return errors.New("firmware does not declare the Add capability")
	}
	a, _, err := s.Asset(s.ctx, r.AssetID)
	if err != nil {
		return err
	}
	if (a.Model != "" && a.Model != owner.Model) || (a.Firmware != "" && a.Firmware != owner.Firmware) {
		return errors.New("the model/firmware declared by the file does not match the current modem")
	}
	if !r.AcceptUnknownCompatibility {
		return errors.New("you must confirm that the external MBN has not been verified by HiDeck and may be incompatible with the current firmware")
	}
	return nil
}

func (s *Service) validateDelete(op *Operation) error {
	if !op.Original.Capabilities.Delete || !hasProfile(op.Original, op.Request.Profile) {
		return errors.New("firmware does not support deletion or the config to delete does not exist")
	}
	policies, err := s.store.Policies(s.ctx)
	if err != nil {
		return err
	}
	for _, p := range policies {
		if p.Mode == "fixed" && p.Profile == op.Request.Profile && p.Model == op.Original.Owner.Model && p.Firmware == op.Original.Owner.Firmware {
			return errors.New("config is still referenced by an MBN policy; change the policy first")
		}
	}
	for _, p := range op.Original.Profiles {
		if p.Name != op.Request.Profile || (!p.Selected && !p.Activated) {
			continue
		}
		if op.Request.Replacement == p.Name {
			return errors.New("an MBN in use requires a different replacement config")
		}
		return validateApply(op.Original, op.Request.Replacement, false, "")
	}
	return nil
}
