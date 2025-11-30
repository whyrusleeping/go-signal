package jsonrpc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// SSEEvent represents a Server-Sent Event.
type SSEEvent struct {
	ID    string
	Event string
	Data  string
}

// MessageEvent represents a received message event from signal-cli.
type MessageEvent struct {
	Account   string           `json:"account"`
	Envelope  *MessageEnvelope `json:"envelope,omitempty"`
	Exception *JsonError       `json:"exception,omitempty"`
}

// MessageEnvelope contains the message envelope data.
type MessageEnvelope struct {
	Source          string       `json:"source,omitempty"`
	SourceNumber    string       `json:"sourceNumber,omitempty"`
	SourceUUID      string       `json:"sourceUuid,omitempty"`
	SourceName      string       `json:"sourceName,omitempty"`
	SourceDevice    int          `json:"sourceDevice,omitempty"`
	Timestamp       int64        `json:"timestamp,omitempty"`
	ServerTimestamp int64        `json:"serverReceivedTimestamp,omitempty"`
	DataMessage     *DataMessage `json:"dataMessage,omitempty"`
	SyncMessage     *SyncMessage `json:"syncMessage,omitempty"`
	TypingMessage   *TypingMsg   `json:"typingMessage,omitempty"`
	ReceiptMessage  *ReceiptMsg  `json:"receiptMessage,omitempty"`
	CallMessage     *CallMessage `json:"callMessage,omitempty"`
}

// CallMessage represents a call-related message.
type CallMessage struct {
	OfferMessage       *CallOffer  `json:"offerMessage,omitempty"`
	AnswerMessage      *CallAnswer `json:"answerMessage,omitempty"`
	BusyMessage        *CallBusy   `json:"busyMessage,omitempty"`
	HangupMessage      *CallHangup `json:"hangupMessage,omitempty"`
	IceUpdateMessages  []IceUpdate `json:"iceUpdateMessages,omitempty"`
	DestinationDeviceID int        `json:"destinationDeviceId,omitempty"`
}

// CallOffer represents a call offer.
type CallOffer struct {
	ID   int64  `json:"id"`
	Type string `json:"type,omitempty"`
}

// CallAnswer represents a call answer.
type CallAnswer struct {
	ID int64 `json:"id"`
}

// CallBusy represents a busy signal.
type CallBusy struct {
	ID int64 `json:"id"`
}

// CallHangup represents a hangup.
type CallHangup struct {
	ID   int64  `json:"id"`
	Type string `json:"type,omitempty"`
}

// IceUpdate represents an ICE candidate update.
type IceUpdate struct {
	ID int64 `json:"id"`
}

// JsonError represents an error from signal-cli.
type JsonError struct {
	Message string `json:"message,omitempty"`
	Type    string `json:"type,omitempty"`
}

// EventHandler is called for each received message event.
type EventHandler func(event MessageEvent)

// SSEClient handles Server-Sent Events from signal-cli.
type SSEClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewSSEClient creates a new SSE client.
func NewSSEClient(baseURL string, opts ...Option) *SSEClient {
	// Strip trailing slash and /api/v1/rpc if present
	baseURL = strings.TrimSuffix(baseURL, "/")
	baseURL = strings.TrimSuffix(baseURL, "/api/v1/rpc")

	c := &SSEClient{
		baseURL:    baseURL,
		httpClient: http.DefaultClient,
	}

	// Apply options (reuse the same Option type)
	client := &Client{httpClient: c.httpClient}
	for _, opt := range opts {
		opt(client)
	}
	c.httpClient = client.httpClient

	return c
}

// Subscribe connects to the SSE endpoint and calls the handler for each message.
// It blocks until the context is canceled or an error occurs.
func (c *SSEClient) Subscribe(ctx context.Context, handler EventHandler) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/events", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	return c.readEvents(ctx, resp.Body, handler)
}

// readEvents parses the SSE stream and dispatches events.
func (c *SSEClient) readEvents(ctx context.Context, r io.Reader, handler EventHandler) error {
	scanner := bufio.NewScanner(r)

	var event SSEEvent
	var dataLines []string

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Text()

		// Empty line marks end of event
		if line == "" {
			if event.Event != "" || len(dataLines) > 0 {
				event.Data = strings.Join(dataLines, "\n")
				if err := c.dispatchEvent(event, handler); err != nil {
					// Log error but continue processing
					fmt.Printf("Error dispatching event: %v\n", err)
				}
				event = SSEEvent{}
				dataLines = nil
			}
			continue
		}

		// Comment line (keepalive)
		if strings.HasPrefix(line, ":") {
			continue
		}

		// Parse field
		if strings.HasPrefix(line, "id:") {
			event.ID = strings.TrimPrefix(line, "id:")
			event.ID = strings.TrimSpace(event.ID)
		} else if strings.HasPrefix(line, "event:") {
			event.Event = strings.TrimPrefix(line, "event:")
			event.Event = strings.TrimSpace(event.Event)
		} else if strings.HasPrefix(line, "data:") {
			data := strings.TrimPrefix(line, "data:")
			data = strings.TrimSpace(data)
			dataLines = append(dataLines, data)
		} else if line == "data" {
			// Empty data field
			dataLines = append(dataLines, "")
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading stream: %w", err)
	}

	return nil
}

// dispatchEvent processes a single SSE event.
func (c *SSEClient) dispatchEvent(event SSEEvent, handler EventHandler) error {
	if event.Event != "receive" {
		// Ignore non-receive events
		return nil
	}

	if event.Data == "" {
		return nil
	}

	var msg MessageEvent
	if err := json.Unmarshal([]byte(event.Data), &msg); err != nil {
		return fmt.Errorf("failed to unmarshal event data: %w", err)
	}

	handler(msg)
	return nil
}

// SubscribeMessages is a convenience method that returns a channel of message events.
func (c *SSEClient) SubscribeMessages(ctx context.Context) (<-chan MessageEvent, <-chan error) {
	events := make(chan MessageEvent, 100)
	errs := make(chan error, 1)

	go func() {
		defer close(events)
		defer close(errs)

		err := c.Subscribe(ctx, func(event MessageEvent) {
			select {
			case events <- event:
			case <-ctx.Done():
			}
		})

		if err != nil && ctx.Err() == nil {
			errs <- err
		}
	}()

	return events, errs
}
