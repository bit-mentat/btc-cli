package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Request is a JSON-RPC 1.0 request body, the dialect Bitcoin Core speaks.
type Request struct {
	Version string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

// Error is the structured error object bitcoind returns in the "error" field.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s (code %d)", e.Message, e.Code)
}

// Response mirrors the wire format. Result stays raw so we never re-encode
// numbers -- decoding into map[string]any would turn 0.00000100 into 1e-06.
type Response struct {
	Result json.RawMessage `json:"result"`
	Error  *Error          `json:"error"`
	ID     string          `json:"id"`
}

type Client struct {
	URL      string
	User     string
	Password string
	Wallet   string
	HTTP     *http.Client
}

func New(rpcURL, user, password, wallet string) *Client {
	return &Client{
		URL:      rpcURL,
		User:     user,
		Password: password,
		Wallet:   wallet,
		HTTP:     &http.Client{Timeout: 60 * time.Second},
	}
}

// endpoint appends /wallet/<name> when a wallet is selected, which is how
// bitcoind routes wallet-scoped methods on a multi-wallet node.
func (c *Client) endpoint() string {
	if c.Wallet == "" {
		return c.URL
	}
	return strings.TrimRight(c.URL, "/") + "/wallet/" + url.PathEscape(c.Wallet)
}

// Call sends one JSON-RPC request. params may be []any (positional) or
// map[string]any (named); nil becomes an empty positional list.
func (c *Client) Call(method string, params any) (json.RawMessage, error) {
	if params == nil {
		params = []any{}
	}

	payload, err := json.Marshal(Request{
		Version: "1.0",
		ID:      "btc-cli",
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, fmt.Errorf("encoding request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.endpoint(), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.User, c.Password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connecting to %s: %w", c.URL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// bitcoind returns HTTP 500 with a perfectly good JSON-RPC error body for
	// method-level failures, so parse before looking at the status code.
	var r Response
	if err := json.Unmarshal(body, &r); err != nil {
		// Auth failures and 404s come back as plain text or HTML instead.
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			msg = "empty response body"
		}
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, msg)
	}
	if r.Error != nil {
		return nil, r.Error
	}
	return r.Result, nil
}

// Methods asks the node for its command list and returns just the method
// names, for tab completion.
func (c *Client) Methods() ([]string, error) {
	raw, err := c.Call("help", nil)
	if err != nil {
		return nil, err
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return nil, err
	}

	var names []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		// Skip blanks and "== Blockchain ==" section headers.
		if line == "" || strings.HasPrefix(line, "==") {
			continue
		}
		names = append(names, strings.Fields(line)[0])
	}
	return names, nil
}
