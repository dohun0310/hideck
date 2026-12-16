// Package mms retrieves MMS bodies from the carrier MMSC and caches them.
//
// Korean carriers only serve MMS content over the cellular data path, so the
// HTTP request is bound to the modem network interface. The service never
// sends M-NotifyResp/M-Acknowledge: on KT that tells the MMSC to delete the
// stored original.
package mms

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yibaiba/hideck/pkg/mmsenc"
)

const (
	defaultMaxBytes = 2 << 20 // MMS size class limits stay well below this.
	defaultTimeout  = 30 * time.Second
	userAgent       = "Android-Mms/2.0"
)

// ErrNotRetrieveConf means the MMSC answered with something other than a
// retrieved message (an error page, an expired notice, ...).
var ErrNotRetrieveConf = errors.New("mms: response is not an m-retrieve-conf")

// TransportFactory builds the HTTP transport for one network interface.
type TransportFactory func(iface string) http.RoundTripper

// Service fetches MMS bodies and caches the raw PDU under Dir.
type Service struct {
	Dir          string
	NewTransport TransportFactory
	MaxBytes     int64
	Timeout      time.Duration

	mu    sync.Mutex
	locks map[uint]*sync.Mutex
}

// NewService returns a service caching under dir and binding requests to the
// modem interface.
func NewService(dir string) *Service {
	return &Service{Dir: dir, NewTransport: InterfaceTransport}
}

// InterfaceTransport returns a transport whose connections are bound to iface
// (all interfaces when iface is empty).
func InterfaceTransport(iface string) http.RoundTripper {
	dialer := &net.Dialer{Timeout: 15 * time.Second, Control: bindToDevice(iface)}
	return &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		ResponseHeaderTimeout: 20 * time.Second,
		DisableKeepAlives:     true,
	}
}

// Get returns the MMS stored for message id, fetching contentURL over iface
// on the first call.
func (s *Service) Get(ctx context.Context, id uint, contentURL, iface string) (*mmsenc.Message, error) {
	lock := s.lockFor(id)
	lock.Lock()
	defer lock.Unlock()

	path := s.path(id)
	if data, err := os.ReadFile(path); err == nil {
		return mmsenc.Decode(data)
	}
	data, err := s.fetch(ctx, contentURL, iface)
	if err != nil {
		return nil, err
	}
	msg, err := mmsenc.Decode(data)
	if err != nil {
		return nil, fmt.Errorf("mms: decode: %w", err)
	}
	if msg.MessageType != mmsenc.MessageTypeRetrieveConf {
		return nil, ErrNotRetrieveConf
	}
	if err := writeFileAtomic(path, data); err != nil {
		return nil, err
	}
	return msg, nil
}

// Remove deletes the cached body of message id.
func (s *Service) Remove(id uint) error {
	err := os.Remove(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Service) fetch(ctx context.Context, contentURL, iface string) ([]byte, error) {
	if !strings.HasPrefix(contentURL, "http://") && !strings.HasPrefix(contentURL, "https://") {
		return nil, fmt.Errorf("mms: unsupported content location %q", contentURL)
	}
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, contentURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "*/*, application/vnd.wap.mms-message, application/vnd.wap.sic")
	newTransport := s.NewTransport
	if newTransport == nil {
		newTransport = InterfaceTransport
	}
	client := &http.Client{Transport: newTransport(iface)}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("mms: fetch via %s: %w", ifaceLabel(iface), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mms: MMSC returned HTTP %d", resp.StatusCode)
	}
	limit := s.MaxBytes
	if limit <= 0 {
		limit = defaultMaxBytes
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("mms: read body: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("mms: body exceeds %d bytes", limit)
	}
	return data, nil
}

func (s *Service) path(id uint) string {
	return filepath.Join(s.Dir, fmt.Sprintf("%d.mms", id))
}

func (s *Service) lockFor(id uint) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.locks == nil {
		s.locks = map[uint]*sync.Mutex{}
	}
	lock, ok := s.locks[id]
	if !ok {
		lock = &sync.Mutex{}
		s.locks[id] = lock
	}
	return lock
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mms-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func ifaceLabel(iface string) string {
	if iface == "" {
		return "default route"
	}
	return iface
}
