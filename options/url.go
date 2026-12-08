package options

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"

	"github.com/imgproxy/imgproxy/v3/config"
)

const (
	urlTokenPlain     = "plain"
	urlTokenEncrypted = "enc"
)

func preprocessURL(u string) string {
	for _, repl := range config.URLReplacements {
		u = repl.Regexp.ReplaceAllString(u, repl.Replacement)
	}

	if len(config.BaseURL) == 0 || strings.HasPrefix(u, config.BaseURL) {
		return u
	}

	return fmt.Sprintf("%s%s", config.BaseURL, u)
}

func decodeBase64URL(parts []string) (string, string, error) {
	var format string

	if len(parts) > 1 && config.Base64URLIncludesFilename {
		parts = parts[:len(parts)-1]
	}

	encoded := strings.Join(parts, "")
	urlParts := strings.Split(encoded, ".")

	if len(urlParts[0]) == 0 {
		return "", "", newInvalidURLError("Image URL is empty")
	}

	if len(urlParts) > 2 {
		return "", "", newInvalidURLError("Multiple formats are specified: %s", encoded)
	}

	if len(urlParts) == 2 && len(urlParts[1]) > 0 {
		format = urlParts[1]
	}

	imageURL, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(urlParts[0], "="))
	if err != nil {
		return "", "", newInvalidURLError("Invalid url encoding: %s", encoded)
	}

	return preprocessURL(string(imageURL)), format, nil
}

func decodePlainURL(parts []string) (string, string, error) {
	var format string

	encoded := strings.Join(parts, "/")
	urlParts := strings.Split(encoded, "@")

	if len(urlParts[0]) == 0 {
		return "", "", newInvalidURLError("Image URL is empty")
	}

	if len(urlParts) > 2 {
		return "", "", newInvalidURLError("Multiple formats are specified: %s", encoded)
	}

	if len(urlParts) == 2 && len(urlParts[1]) > 0 {
		format = urlParts[1]
	}

	unescaped, err := url.PathUnescape(urlParts[0])
	if err != nil {
		return "", "", newInvalidURLError("Invalid url encoding: %s", encoded)
	}

	return preprocessURL(unescaped), format, nil
}

// decodeEncryptedURL reads a source URL encrypted the way imgproxy Pro expects
// it: AES-CBC with IMGPROXY_SOURCE_URL_ENCRYPTION_KEY, the IV as the first
// block, PKCS #7 padding, then base64url like a base64 source URL.
func decodeEncryptedURL(parts []string) (string, string, error) {
	if len(config.SourceURLEncryptionKey) == 0 {
		return "", "", newInvalidURLError("Encrypted source URLs need IMGPROXY_SOURCE_URL_ENCRYPTION_KEY")
	}

	var format string

	if len(parts) > 1 && config.Base64URLIncludesFilename {
		parts = parts[:len(parts)-1]
	}

	encoded := strings.Join(parts, "")
	urlParts := strings.Split(encoded, ".")

	if len(urlParts) > 2 {
		return "", "", newInvalidURLError("Multiple formats are specified: %s", encoded)
	}

	if len(urlParts) == 2 && len(urlParts[1]) > 0 {
		format = urlParts[1]
	}

	ciphertext, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(urlParts[0], "="))
	if err != nil || len(ciphertext) < 2*aes.BlockSize || len(ciphertext)%aes.BlockSize != 0 {
		return "", "", newInvalidURLError("Invalid encrypted url: %s", encoded)
	}

	block, err := aes.NewCipher(config.SourceURLEncryptionKey)
	if err != nil {
		return "", "", newInvalidURLError("Invalid source URL encryption key")
	}

	iv, ciphertext := ciphertext[:aes.BlockSize], ciphertext[aes.BlockSize:]
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)

	imageURL, ok := unpadPKCS7(plaintext)
	if !ok || len(imageURL) == 0 {
		return "", "", newInvalidURLError("Invalid encrypted url: %s", encoded)
	}

	return preprocessURL(string(imageURL)), format, nil
}

func unpadPKCS7(b []byte) ([]byte, bool) {
	n := int(b[len(b)-1])
	if n == 0 || n > aes.BlockSize || n > len(b) {
		return nil, false
	}

	if !bytes.Equal(b[len(b)-n:], bytes.Repeat([]byte{byte(n)}, n)) {
		return nil, false
	}

	return b[:len(b)-n], true
}

func DecodeURL(parts []string) (string, string, error) {
	if len(parts) == 0 {
		return "", "", newInvalidURLError("Image URL is empty")
	}

	if parts[0] == urlTokenPlain && len(parts) > 1 {
		return decodePlainURL(parts[1:])
	}

	if parts[0] == urlTokenEncrypted && len(parts) > 1 {
		return decodeEncryptedURL(parts[1:])
	}

	return decodeBase64URL(parts)
}
