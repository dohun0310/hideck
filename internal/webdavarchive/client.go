package webdavarchive

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

const (
	defaultTimeout = 30 * time.Second
	maxErrorBody   = 4096
)

type ClientConfig struct {
	Endpoint string
	Username string
	Password string
	BasePath string
	Timeout  time.Duration
}

type Client struct {
	baseURL  *url.URL
	username string
	password string
	basePath string
	http     *http.Client
}

type Upload struct {
	RemotePath  string
	Data        []byte
	ContentType string
}

type FileUpload struct {
	RemotePath  string
	LocalPath   string
	ContentType string
}

type requestOptions struct {
	Method        string
	RemotePath    string
	Body          io.Reader
	Headers       map[string]string
	ContentLength int64
	Accepted      []int
	IncludeBase   bool
}

func NewClient(config ClientConfig) (*Client, error) {
	endpoint, err := parseEndpoint(config.Endpoint)
	if err != nil {
		return nil, err
	}
	basePath, err := cleanRelativePath(config.BasePath)
	if err != nil {
		return nil, fmt.Errorf("invalid WebDAV base directory: %w", err)
	}
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}
	return &Client{
		baseURL: endpoint, username: strings.TrimSpace(config.Username), password: config.Password,
		basePath: basePath,
		http: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

func parseEndpoint(raw string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || endpoint == nil || endpoint.Host == "" {
		return nil, errors.New("invalid WebDAV URL")
	}
	if endpoint.Scheme != "http" && endpoint.Scheme != "https" {
		return nil, errors.New("WebDAV URL must use http or https")
	}
	if endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, errors.New("WebDAV URL must not contain credentials, query parameters or a fragment")
	}
	return endpoint, nil
}

func (c *Client) Probe(ctx context.Context) error {
	var token [8]byte
	if _, err := rand.Read(token[:]); err != nil {
		return fmt.Errorf("failed to generate WebDAV probe identifier: %w", err)
	}
	name := ".hideck-probe-" + hex.EncodeToString(token[:])
	if err := c.Put(ctx, Upload{
		RemotePath: name, Data: []byte("hideck webdav probe\n"), ContentType: "text/plain; charset=utf-8",
	}); err != nil {
		return err
	}
	if err := c.delete(ctx, name); err != nil {
		return fmt.Errorf("WebDAV probe file cleanup failed: %w", err)
	}
	return nil
}

func (c *Client) Put(ctx context.Context, upload Upload) error {
	return c.putReader(ctx, upload.RemotePath, bytes.NewReader(upload.Data), int64(len(upload.Data)), upload.ContentType)
}

func (c *Client) PutFile(ctx context.Context, upload FileUpload) error {
	file, info, err := openRegularFile(upload.LocalPath)
	if err != nil {
		return fmt.Errorf("failed to open archive file: %w", err)
	}
	defer file.Close()
	return c.putReader(ctx, upload.RemotePath, file, info.Size(), upload.ContentType)
}

func (c *Client) putReader(ctx context.Context, remotePath string, body io.Reader, size int64, contentType string) error {
	cleaned, err := cleanRelativePath(remotePath)
	if err != nil || cleaned == "" {
		return errors.New("invalid WebDAV file path")
	}
	if err := c.ensureDir(ctx, path.Dir(cleaned)); err != nil {
		return err
	}
	headers := map[string]string{"Content-Type": contentType}
	return c.request(ctx, requestOptions{
		Method: http.MethodPut, RemotePath: cleaned, Body: body, Headers: headers, ContentLength: size,
		Accepted: []int{http.StatusOK, http.StatusCreated, http.StatusNoContent}, IncludeBase: true,
	})
}

func (c *Client) ensureDir(ctx context.Context, relativeDir string) error {
	if relativeDir == "." {
		relativeDir = ""
	}
	joined := strings.Trim(strings.Join([]string{c.basePath, relativeDir}, "/"), "/")
	if joined == "" {
		return nil
	}
	parts := strings.Split(joined, "/")
	for index := range parts {
		directory := strings.Join(parts[:index+1], "/")
		err := c.request(ctx, requestOptions{
			Method: "MKCOL", RemotePath: directory,
			Accepted: []int{http.StatusOK, http.StatusCreated, http.StatusNoContent, http.StatusMethodNotAllowed},
		})
		if err != nil {
			return fmt.Errorf("create WebDAV directory %q: %w", directory, err)
		}
	}
	return nil
}

func (c *Client) delete(ctx context.Context, remotePath string) error {
	return c.request(ctx, requestOptions{
		Method: http.MethodDelete, RemotePath: remotePath, IncludeBase: true,
		Accepted: []int{http.StatusOK, http.StatusNoContent, http.StatusNotFound},
	})
}

func (c *Client) request(ctx context.Context, options requestOptions) error {
	requestURL, err := c.resolve(options.RemotePath, options.IncludeBase)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, options.Method, requestURL.String(), options.Body)
	if err != nil {
		return fmt.Errorf("failed to create WebDAV request: %w", err)
	}
	if options.ContentLength > 0 {
		request.ContentLength = options.ContentLength
	}
	if c.username != "" || c.password != "" {
		request.SetBasicAuth(c.username, c.password)
	}
	for key, value := range options.Headers {
		request.Header.Set(key, value)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("WebDAV %s request failed: %w", options.Method, err)
	}
	defer response.Body.Close()
	for _, status := range options.Accepted {
		if response.StatusCode == status {
			_, _ = io.Copy(io.Discard, response.Body)
			return nil
		}
	}
	message, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))
	return fmt.Errorf("WebDAV %s returned %s: %s", options.Method, response.Status, c.redactCredentials(string(message)))
}

func (c *Client) redactCredentials(message string) string {
	message = strings.TrimSpace(message)
	values := []string{c.password}
	if c.username != "" || c.password != "" {
		values = append(values, base64.StdEncoding.EncodeToString([]byte(c.username+":"+c.password)))
	}
	for _, value := range values {
		if value != "" {
			message = strings.ReplaceAll(message, value, "[REDACTED]")
		}
	}
	return message
}

func (c *Client) resolve(remotePath string, includeBase bool) (*url.URL, error) {
	cleaned, err := cleanRelativePath(remotePath)
	if err != nil {
		return nil, err
	}
	resolved := *c.baseURL
	if includeBase {
		resolved.Path = path.Join(c.baseURL.Path, c.basePath, cleaned)
	} else {
		resolved.Path = path.Join(c.baseURL.Path, cleaned)
	}
	return &resolved, nil
}

func cleanRelativePath(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" || value == "." {
		return "", nil
	}
	if strings.HasPrefix(value, "/") {
		return "", errors.New("path must be relative")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == ".." || segment == "." || segment == "" {
			return "", errors.New("path contains an invalid segment")
		}
	}
	return path.Clean(value), nil
}
