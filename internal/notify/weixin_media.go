package notify

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	weixinMediaFile         = 3
	weixinItemFile          = 4
	defaultWeixinCDNBaseURL = "https://novac2c.cdn.weixin.qq.com/c2c"
)

type weixinUploadRequest struct {
	Credentials WeixinQRCredentials
	Target      string
	FileKey     string
	RawSize     int
	RawMD5      string
	CipherSize  int
	AESKeyHex   string
}

type weixinUploadResponse struct {
	Ret           int    `json:"ret"`
	ErrCode       int    `json:"errcode"`
	ErrMsg        string `json:"errmsg"`
	UploadParam   string `json:"upload_param"`
	UploadFullURL string `json:"upload_full_url"`
}

type weixinFileItemInput struct {
	Filename       string
	RawSize        int
	Key            []byte
	EncryptedParam string
}

func (w *WeixinChannel) SendNotificationWithAttachments(ctx NotificationContext, attachments []CommandAttachment) error {
	state := w.snapshotState()
	target := strings.TrimSpace(state.Weixin.DefaultTarget)
	if target == "" {
		return errors.New("personal WeChat has no default notification target yet")
	}
	var sendErrors []error
	for _, attachment := range attachments {
		if err := w.sendAttachment(context.Background(), target, attachment); err != nil {
			sendErrors = append(sendErrors, err)
		}
	}
	if err := w.sendTo(context.Background(), target, ctx.Text); err != nil {
		sendErrors = append(sendErrors, err)
	}
	return errors.Join(sendErrors...)
}

func (w *WeixinChannel) sendAttachment(ctx context.Context, target string, attachment CommandAttachment) error {
	path := strings.TrimSpace(attachment.Path)
	if path == "" {
		return errors.New("recording attachment is missing a server file path")
	}
	plaintext, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read recording file: %w", err)
	}
	state := w.snapshotState()
	contextToken, err := requiredWeixinContextToken(state, target)
	if err != nil {
		return err
	}
	key := make([]byte, aes.BlockSize)
	if _, err := rand.Read(key); err != nil {
		return fmt.Errorf("failed to generate WeChat media key: %w", err)
	}
	ciphertext, err := encryptWeixinMedia(plaintext, key)
	if err != nil {
		return err
	}
	fileKey, err := randomHex(16)
	if err != nil {
		return fmt.Errorf("failed to generate WeChat media file ID: %w", err)
	}
	credentials := weixinCredentials(state)
	upload, err := w.requestUpload(ctx, weixinUploadRequest{
		Credentials: credentials, Target: target, FileKey: fileKey, RawSize: len(plaintext),
		RawMD5: fmt.Sprintf("%x", md5.Sum(plaintext)), CipherSize: len(ciphertext), AESKeyHex: hex.EncodeToString(key),
	})
	if err != nil {
		return err
	}
	uploadURL, err := w.resolveUploadURL(upload, fileKey)
	if err != nil {
		return err
	}
	encryptedParam, err := w.uploadCiphertext(ctx, uploadURL, ciphertext)
	if err != nil {
		return err
	}
	filename := strings.TrimSpace(attachment.Recording)
	if filename == "" {
		filename = filepath.Base(path)
	}
	item := buildWeixinFileItem(weixinFileItemInput{
		Filename: filename, RawSize: len(plaintext), Key: key, EncryptedParam: encryptedParam,
	})
	return w.sendWithContext(target, contextToken, func(activeToken string) error {
		return w.client.sendItem(ctx, weixinSendItemRequest{
			Credentials: credentials, Target: target, Item: item,
			ContextToken: activeToken,
		})
	})
}

func (w *WeixinChannel) requestUpload(ctx context.Context, input weixinUploadRequest) (weixinUploadResponse, error) {
	var response weixinUploadResponse
	err := w.client.post(ctx, weixinPostRequest{
		Credentials: input.Credentials, Endpoint: "/ilink/bot/getuploadurl",
		Payload: map[string]any{
			"filekey": input.FileKey, "media_type": weixinMediaFile, "to_user_id": input.Target,
			"rawsize": input.RawSize, "rawfilemd5": input.RawMD5, "filesize": input.CipherSize,
			"no_need_thumb": true, "aeskey": input.AESKeyHex,
		}, Target: &response,
	})
	if err != nil {
		return response, err
	}
	if response.Ret != 0 || response.ErrCode != 0 {
		return response, fmt.Errorf("iLink getuploadurl failed: ret=%d errcode=%d errmsg=%s", response.Ret, response.ErrCode, response.ErrMsg)
	}
	return response, nil
}

func (w *WeixinChannel) resolveUploadURL(response weixinUploadResponse, fileKey string) (string, error) {
	value := strings.TrimSpace(response.UploadFullURL)
	if value == "" && strings.TrimSpace(response.UploadParam) != "" {
		baseURL := strings.TrimSpace(w.config.CDNBaseURL)
		if baseURL == "" {
			baseURL = defaultWeixinCDNBaseURL
		}
		value = strings.TrimRight(baseURL, "/") + "/upload?encrypted_query_param=" +
			url.QueryEscape(response.UploadParam) + "&filekey=" + url.QueryEscape(fileKey)
	}
	if value == "" {
		return "", errors.New("iLink getuploadurl returned no upload URL")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.User != nil || (parsed.Scheme != "https" && !isLoopbackHTTP(parsed)) {
		return "", errors.New("invalid WeChat media upload URL")
	}
	if parsed.Scheme == "https" && !strings.HasSuffix(strings.ToLower(parsed.Hostname()), ".qq.com") {
		return "", errors.New("WeChat media upload URL is not a Tencent domain")
	}
	return parsed.String(), nil
}

func (w *WeixinChannel) uploadCiphertext(ctx context.Context, uploadURL string, ciphertext []byte) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, bytes.NewReader(ciphertext))
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	response, err := w.client.httpClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("failed to upload WeChat media: %w", err)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to upload WeChat media: HTTP %d", response.StatusCode)
	}
	value := strings.TrimSpace(response.Header.Get("x-encrypted-param"))
	if value == "" {
		return "", errors.New("WeChat media upload succeeded but x-encrypted-param is missing")
	}
	return value, nil
}

func encryptWeixinMedia(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create WeChat media cipher: %w", err)
	}
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	padded := append(append([]byte(nil), plaintext...), bytes.Repeat([]byte{byte(padding)}, padding)...)
	ciphertext := make([]byte, len(padded))
	for offset := 0; offset < len(padded); offset += aes.BlockSize {
		block.Encrypt(ciphertext[offset:offset+aes.BlockSize], padded[offset:offset+aes.BlockSize])
	}
	return ciphertext, nil
}

func buildWeixinFileItem(input weixinFileItemInput) map[string]any {
	encodedKey := base64.StdEncoding.EncodeToString([]byte(hex.EncodeToString(input.Key)))
	return map[string]any{
		"type": weixinItemFile,
		"file_item": map[string]any{
			"media": map[string]any{
				"encrypt_query_param": input.EncryptedParam, "aes_key": encodedKey, "encrypt_type": 1,
			},
			"file_name": input.Filename, "len": strconv.Itoa(input.RawSize),
		},
	}
}
