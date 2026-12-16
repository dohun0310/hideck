package esim

import (
	"errors"
	"fmt"

	sgp22 "github.com/damonto/euicc-go/v2"
)

const (
	DownloadErrorGeneric                   = "download_failed"
	DownloadErrorEUICCInsufficientMemory   = "euicc_insufficient_memory"
	DownloadErrorEUICCIccidAlreadyExists   = "euicc_iccid_already_exists"
	DownloadErrorEUICCPPRNotAllowed        = "euicc_ppr_not_allowed"
	DownloadErrorEUICCProfileDataMismatch  = "euicc_profile_data_mismatch"
	DownloadErrorEUICCProfileInterrupted   = "euicc_profile_install_interrupted"
	DownloadErrorEUICCProfileInstallFailed = "euicc_profile_install_failed"
)

type DownloadErrorInfo struct {
	Code            string
	Message         string
	Details         string
	BPPCommandID    byte
	BPPErrorReason  byte
	OriginalMessage string
}

type DownloadProfileError struct {
	DownloadErrorInfo
	Err error
}

func NewDownloadProfileError(err error) *DownloadProfileError {
	info := ClassifyDownloadError(err)
	return &DownloadProfileError{
		DownloadErrorInfo: info,
		Err:               err,
	}
}

func (e *DownloadProfileError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "Failed to download profile"
}

func (e *DownloadProfileError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func ClassifyDownloadError(err error) DownloadErrorInfo {
	if err == nil {
		return DownloadErrorInfo{
			Code:    DownloadErrorGeneric,
			Message: "Failed to download profile",
		}
	}

	info := DownloadErrorInfo{
		Code:            DownloadErrorGeneric,
		Message:         fmt.Sprintf("Failed to download profile: %v", err),
		OriginalMessage: err.Error(),
	}

	var bppPtr *sgp22.LoadBoundProfilePackageError
	var bppValue sgp22.LoadBoundProfilePackageError
	if errors.As(err, &bppPtr) && bppPtr != nil {
		info = applyBPPDownloadErrorInfo(info, *bppPtr)
	} else if errors.As(err, &bppValue) {
		info = applyBPPDownloadErrorInfo(info, bppValue)
	}

	return info
}

func applyBPPDownloadErrorInfo(info DownloadErrorInfo, err sgp22.LoadBoundProfilePackageError) DownloadErrorInfo {
	info.BPPCommandID = byte(err.BPPCommandID)
	info.BPPErrorReason = byte(err.ErrorReason)
	info.Details = err.Error()
	info.Code = classifyBPPErrorCode(err)
	info.Message = downloadBPPErrorMessage(err)
	return info
}

func classifyBPPErrorCode(err sgp22.LoadBoundProfilePackageError) string {
	if err.BPPCommandID != sgp22.BPPCommandIDLoadProfileElements {
		return DownloadErrorEUICCProfileInstallFailed
	}
	switch err.ErrorReason {
	case sgp22.BPPErrorReasonInstallFailedDueToICCIDAlreadyExistsOnEUICC:
		return DownloadErrorEUICCIccidAlreadyExists
	case sgp22.BPPErrorReasonInstallFailedDueToInsufficientMemoryForProfile:
		return DownloadErrorEUICCInsufficientMemory
	case sgp22.BPPErrorReasonInstallFailedDueToInterruption:
		return DownloadErrorEUICCProfileInterrupted
	case sgp22.BPPErrorReasonInstallFailedDueToDataMismatch:
		return DownloadErrorEUICCProfileDataMismatch
	case sgp22.BPPErrorReasonPPRNotAllowed:
		return DownloadErrorEUICCPPRNotAllowed
	default:
		return DownloadErrorEUICCProfileInstallFailed
	}
}

func downloadBPPErrorMessage(err sgp22.LoadBoundProfilePackageError) string {
	if err.BPPCommandID != sgp22.BPPCommandIDLoadProfileElements {
		return fmt.Sprintf("eUICC failed to install profile (%s)", err.Error())
	}
	switch err.ErrorReason {
	case sgp22.BPPErrorReasonInstallFailedDueToICCIDAlreadyExistsOnEUICC:
		return "A profile with the same ICCID already exists on the eUICC"
	case sgp22.BPPErrorReasonInstallFailedDueToInsufficientMemoryForProfile:
		return "Not enough eUICC space to install the profile; delete unused profiles and try again"
	case sgp22.BPPErrorReasonInstallFailedDueToInterruption:
		return "Profile installation on the eUICC was interrupted; try again later"
	case sgp22.BPPErrorReasonInstallFailedDueToDataMismatch:
		return "Data verification mismatch while installing the profile on the eUICC"
	case sgp22.BPPErrorReasonPPRNotAllowed:
		return "eUICC policy rules do not allow installing this profile"
	default:
		return fmt.Sprintf("eUICC failed to install profile (%s)", err.Error())
	}
}
