package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ZimiClient struct {
	BaseURL    string
	httpClient *http.Client
}

func NewZimiClient(baseURL string) *ZimiClient {
	if baseURL == "" {
		baseURL = "http://localhost:8899"
	}
	return &ZimiClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *ZimiClient) get(path string, params url.Values) ([]byte, error) {
	u := c.BaseURL + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	resp, err := c.httpClient.Get(u)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("zimi returned %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (c *ZimiClient) postJSON(path string, payload any) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshaling payload: %w", err)
	}
	resp, err := c.httpClient.Post(c.BaseURL+path, "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("POST %s: %w", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("zimi returned %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func (c *ZimiClient) Search(q, zim, lang string, limit, fast int) ([]byte, error) {
	p := url.Values{"q": {q}}
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}
	if zim != "" {
		p.Set("zim", zim)
	}
	if lang != "" {
		p.Set("lang", lang)
	}
	if fast != 0 {
		p.Set("fast", strconv.Itoa(fast))
	}
	return c.get("/search", p)
}

func (c *ZimiClient) Read(zim, path string, maxLength int) ([]byte, error) {
	p := url.Values{"zim": {zim}, "path": {path}}
	if maxLength > 0 {
		p.Set("max_length", strconv.Itoa(maxLength))
	}
	return c.get("/read", p)
}

func (c *ZimiClient) Suggest(q, zim string, limit int) ([]byte, error) {
	p := url.Values{"q": {q}}
	if limit > 0 {
		p.Set("limit", strconv.Itoa(limit))
	}
	if zim != "" {
		p.Set("zim", zim)
	}
	return c.get("/suggest", p)
}

func (c *ZimiClient) List() ([]byte, error) {
	return c.get("/list", nil)
}

func (c *ZimiClient) ArticleLanguages(zim, path string) ([]byte, error) {
	p := url.Values{"zim": {zim}, "path": {path}}
	return c.get("/article-languages", p)
}

func (c *ZimiClient) Snippet(zim, path string) ([]byte, error) {
	p := url.Values{"zim": {zim}, "path": {path}}
	return c.get("/snippet", p)
}

func (c *ZimiClient) Random(zim string) ([]byte, error) {
	p := url.Values{"zim": {zim}}
	return c.get("/random", p)
}

func (c *ZimiClient) Resolve(rawURL string) ([]byte, error) {
	p := url.Values{"url": {rawURL}}
	return c.get("/resolve", p)
}

func (c *ZimiClient) ResolveBatch(urls []string) ([]byte, error) {
	return c.postJSON("/resolve", map[string]any{"urls": urls})
}

func (c *ZimiClient) Health() ([]byte, error) {
	return c.get("/health", nil)
}
