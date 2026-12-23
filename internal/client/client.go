package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	version "terraform-provider-trocco/version"
)

const (
	RegionJapan  = "japan"
	BaseURLJapan = "https://trocco.io"
)

var RegionBaseURLMap = map[string]string{
	RegionJapan: BaseURLJapan,
}

type TroccoClient struct {
	BaseURL    string
	APIKey     string
	httpClient *http.Client
}

func NewTroccoClient(apiKey string) *TroccoClient {
	return &TroccoClient{
		BaseURL:    BaseURLJapan,
		APIKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func NewTroccoClientWithRegion(apiKey, region string) (*TroccoClient, error) {
	baseURL, ok := RegionBaseURLMap[region]
	if !ok {
		return nil, fmt.Errorf("invalid region: %s", region)
	}
	return &TroccoClient{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		httpClient: &http.Client{},
	}, nil
}

func NewDevTroccoClient(apiKey, baseURL string) *TroccoClient {
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true, // #nosec G402 - Dev environment only
			},
		},
	}
	return &TroccoClient{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		httpClient: httpClient,
	}
}

type ErrorOutput struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// errorMessage picks the message out of an error response. When there is no
// message to pick, the body is returned as it is, and the status when the body
// is empty as well, so that a response the provider does not know about still
// reaches the user instead of being dropped.
func errorMessage(body []byte, status string) string {
	var errorOutput ErrorOutput
	if err := json.Unmarshal(body, &errorOutput); err == nil {
		if errorOutput.Error != "" {
			return errorOutput.Error
		}
		if errorOutput.Message != "" {
			return errorOutput.Message
		}
	}

	message := strings.TrimSpace(string(body))
	if message == "" {
		return status
	}
	return fmt.Sprintf("%s: %s", status, message)
}

func (client *TroccoClient) do(
	method, path string, input interface{}, output interface{},
) error {
	var reqBody io.Reader
	if input != nil {
		b, err := json.Marshal(input)
		if err != nil {
			return err
		}
		reqBody = bytes.NewBuffer(b)
	}

	url := client.BaseURL + path
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Token "+client.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-trocco "+version.ProviderVersion)
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			log.Printf("failed to close response body: %v", err)
		}
	}()
	if resp.StatusCode >= 400 {
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		return errors.New(errorMessage(respBody, resp.Status))
	}
	if output == nil {
		return nil
	}
	respBody, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}
	err = json.Unmarshal(respBody, output)
	if err != nil {
		return err
	}
	return nil
}
