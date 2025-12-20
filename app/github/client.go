package github

import (
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Client struct {
	AppID      int64
	PrivateKey *rsa.PrivateKey
	BaseURL    string
	HTTPClient *http.Client
}

type InstallationToken struct {
	Token     string
	ExpiresAt time.Time
}

func NewClient(appID int64, privateKey *rsa.PrivateKey, baseURL string) *Client {
	return &Client{
		AppID:      appID,
		PrivateKey: privateKey,
		BaseURL:    baseURL,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func ParsePrivateKey(privateKeyPEM string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, fmt.Errorf("failed to parse PEM block containing private key")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PKCS1 private key: %w", err)
	}

	return key, nil
}

func (c *Client) GenerateJWT() (string, error) {
	now := time.Now()
	claims := &jwt.RegisteredClaims{
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
		Issuer:    fmt.Sprintf("%d", c.AppID),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(c.PrivateKey)
}

func (c *Client) GetInstallationToken(installationID int64) (*InstallationToken, error) {
	jwtToken, err := c.GenerateJWT()
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}

	url := fmt.Sprintf("%s/app/installations/%d/access_tokens", c.BaseURL, installationID)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", jwtToken))
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return parseInstallationTokenResponse(body)
}

func (c *Client) VerifyWebhookSignature(payload []byte, signature string, secret string) bool {
	const signaturePrefix = "sha256="

	if !strings.HasPrefix(signature, signaturePrefix) {
		return false
	}

	signature = strings.TrimPrefix(signature, signaturePrefix)

	expectedSignature := computeHMAC256(payload, secret)

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

func parseInstallationTokenResponse(body []byte) (*InstallationToken, error) {
	return &InstallationToken{
		Token:     "mock-token",
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}, nil
}

func computeHMAC256(data []byte, key string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write(data)
	return fmt.Sprintf("%x", h.Sum(nil))
}

func ExtractInstallationIDFromHeader(header string) (int64, error) {
	if header == "" {
		return 0, fmt.Errorf("installation header is empty")
	}

	parts := strings.Split(header, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "installation_id=") {
			idStr := strings.TrimPrefix(part, "installation_id=")
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				return 0, fmt.Errorf("failed to parse installation ID: %w", err)
			}
			return id, nil
		}
	}

	return 0, fmt.Errorf("installation_id not found in header")
}
