package jsonrpc

import (
	"context"
)

// SignalClient wraps Client with signal-cli specific methods.
type SignalClient struct {
	*Client
	Account string
}

// NewSignalClient creates a new signal-cli JSON-RPC client.
func NewSignalClient(endpoint, account string, opts ...Option) *SignalClient {
	return &SignalClient{
		Client:  NewClient(endpoint, opts...),
		Account: account,
	}
}

// SendParams contains parameters for sending a message.
type SendParams struct {
	Recipients  []string     `json:"recipient,omitempty"`
	GroupID     string       `json:"groupId,omitempty"`
	Message     string       `json:"message,omitempty"`
	Attachments []Attachment `json:"attachment,omitempty"`
	Mentions    []Mention    `json:"mention,omitempty"`
	QuoteAuthor string       `json:"quoteAuthor,omitempty"`
	QuoteTS     int64        `json:"quoteTimestamp,omitempty"`
	QuoteMsg    string       `json:"quoteMessage,omitempty"`
	Sticker     string       `json:"sticker,omitempty"`
	EditTS      int64        `json:"editTimestamp,omitempty"`
}

// Attachment represents a file attachment.
type Attachment struct {
	Filename    string `json:"filename,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Data        string `json:"data,omitempty"` // base64 encoded
}

// Mention represents a mention in a message.
type Mention struct {
	Start  int    `json:"start"`
	Length int    `json:"length"`
	UUID   string `json:"uuid"`
}

// SendResult contains the result of sending a message.
type SendResult struct {
	Timestamp int64              `json:"timestamp"`
	Results   []SendResultDetail `json:"results"`
}

// SendResultDetail contains details about each recipient's result.
type SendResultDetail struct {
	RecipientAddress RecipientAddress `json:"recipientAddress"`
	Type             string           `json:"type"`
	NetworkFailure   bool             `json:"networkFailure,omitempty"`
	UnregisteredUser bool             `json:"unregisteredUser,omitempty"`
}

// RecipientAddress contains address information for a recipient.
type RecipientAddress struct {
	UUID   string `json:"uuid,omitempty"`
	Number string `json:"number,omitempty"`
}

// Send sends a message to recipients or a group.
func (c *SignalClient) Send(ctx context.Context, params SendParams) (*SendResult, error) {
	p := map[string]any{
		"account": c.Account,
	}
	if len(params.Recipients) > 0 {
		p["recipient"] = params.Recipients
	}
	if params.GroupID != "" {
		p["groupId"] = params.GroupID
	}
	if params.Message != "" {
		p["message"] = params.Message
	}
	if len(params.Attachments) > 0 {
		p["attachment"] = params.Attachments
	}
	if len(params.Mentions) > 0 {
		p["mention"] = params.Mentions
	}
	if params.QuoteAuthor != "" {
		p["quoteAuthor"] = params.QuoteAuthor
		p["quoteTimestamp"] = params.QuoteTS
		p["quoteMessage"] = params.QuoteMsg
	}
	if params.Sticker != "" {
		p["sticker"] = params.Sticker
	}
	if params.EditTS != 0 {
		p["editTimestamp"] = params.EditTS
	}

	var result SendResult
	if err := c.Call(ctx, "send", p, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Envelope represents a received message envelope.
type Envelope struct {
	Source         string       `json:"source,omitempty"`
	SourceNumber   string       `json:"sourceNumber,omitempty"`
	SourceUUID     string       `json:"sourceUuid,omitempty"`
	SourceName     string       `json:"sourceName,omitempty"`
	SourceDevice   int          `json:"sourceDevice,omitempty"`
	Timestamp      int64        `json:"timestamp,omitempty"`
	DataMessage    *DataMessage `json:"dataMessage,omitempty"`
	SyncMessage    *SyncMessage `json:"syncMessage,omitempty"`
	TypingMessage  *TypingMsg   `json:"typingMessage,omitempty"`
	ReceiptMessage *ReceiptMsg  `json:"receiptMessage,omitempty"`
}

// DataMessage contains the content of a received message.
type DataMessage struct {
	Timestamp        int64               `json:"timestamp,omitempty"`
	Message          string              `json:"message,omitempty"`
	ExpiresInSeconds int                 `json:"expiresInSeconds,omitempty"`
	ViewOnce         bool                `json:"viewOnce,omitempty"`
	Reaction         *Reaction           `json:"reaction,omitempty"`
	Quote            *Quote              `json:"quote,omitempty"`
	Mentions         []MentionReceived   `json:"mentions,omitempty"`
	Attachments      []AttachmentReceived `json:"attachments,omitempty"`
	Sticker          *StickerReceived    `json:"sticker,omitempty"`
	GroupInfo        *GroupInfo          `json:"groupInfo,omitempty"`
}

// SyncMessage contains synced message data.
type SyncMessage struct {
	SentMessage *SentMessage `json:"sentMessage,omitempty"`
}

// SentMessage represents a synced sent message.
type SentMessage struct {
	Destination     string       `json:"destination,omitempty"`
	DestinationUUID string       `json:"destinationUuid,omitempty"`
	Timestamp       int64        `json:"timestamp,omitempty"`
	Message         string       `json:"message,omitempty"`
	ExpiresIn       int          `json:"expiresInSeconds,omitempty"`
	GroupInfo       *GroupInfo   `json:"groupInfo,omitempty"`
}

// Reaction represents a message reaction.
type Reaction struct {
	Emoji            string `json:"emoji"`
	TargetAuthor     string `json:"targetAuthor,omitempty"`
	TargetAuthorUUID string `json:"targetAuthorUuid,omitempty"`
	TargetTimestamp  int64  `json:"targetSentTimestamp"`
	IsRemove         bool   `json:"isRemove,omitempty"`
}

// Quote represents a quoted message.
type Quote struct {
	ID       int64  `json:"id"`
	Author   string `json:"author,omitempty"`
	AuthorUUID string `json:"authorUuid,omitempty"`
	Text     string `json:"text,omitempty"`
}

// MentionReceived represents a received mention.
type MentionReceived struct {
	Start  int    `json:"start"`
	Length int    `json:"length"`
	UUID   string `json:"uuid"`
	Number string `json:"number,omitempty"`
}

// AttachmentReceived represents a received attachment.
type AttachmentReceived struct {
	ContentType string `json:"contentType,omitempty"`
	Filename    string `json:"filename,omitempty"`
	ID          string `json:"id,omitempty"`
	Size        int64  `json:"size,omitempty"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
}

// StickerReceived represents a received sticker.
type StickerReceived struct {
	PackID    string `json:"packId"`
	StickerID int    `json:"stickerId"`
}

// GroupInfo contains group information.
type GroupInfo struct {
	GroupID string `json:"groupId"`
	Type    string `json:"type,omitempty"`
}

// TypingMsg represents a typing indicator.
type TypingMsg struct {
	Action    string `json:"action"`
	Timestamp int64  `json:"timestamp"`
	GroupID   string `json:"groupId,omitempty"`
}

// ReceiptMsg represents a receipt message.
type ReceiptMsg struct {
	Type       string  `json:"type"`
	Timestamps []int64 `json:"timestamps"`
}

// ReceiveResult contains received messages.
type ReceiveResult struct {
	Envelope Envelope `json:"envelope"`
	Account  string   `json:"account"`
}

// Receive receives pending messages.
func (c *SignalClient) Receive(ctx context.Context, timeout float64) ([]ReceiveResult, error) {
	p := map[string]any{
		"account": c.Account,
	}
	if timeout > 0 {
		p["timeout"] = timeout
	}

	var result []ReceiveResult
	if err := c.Call(ctx, "receive", p, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Account represents a registered signal account.
type Account struct {
	Number     string `json:"number"`
	UUID       string `json:"uuid"`
	DeviceID   int    `json:"deviceId,omitempty"`
	Registered bool   `json:"registered,omitempty"`
}

// ListAccounts lists all registered accounts.
func (c *SignalClient) ListAccounts(ctx context.Context) ([]Account, error) {
	var result []Account
	if err := c.Call(ctx, "listAccounts", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Group represents a Signal group.
type Group struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Description       string   `json:"description,omitempty"`
	IsMember          bool     `json:"isMember"`
	IsBlocked         bool     `json:"isBlocked"`
	Members           []string `json:"members,omitempty"`
	PendingMembers    []string `json:"pendingMembers,omitempty"`
	RequestingMembers []string `json:"requestingMembers,omitempty"`
	Admins            []string `json:"admins,omitempty"`
	InviteLink        string   `json:"groupInviteLink,omitempty"`
}

// ListGroups lists all groups for the account.
func (c *SignalClient) ListGroups(ctx context.Context) ([]Group, error) {
	p := map[string]any{
		"account": c.Account,
	}
	var result []Group
	if err := c.Call(ctx, "listGroups", p, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Contact represents a Signal contact.
type Contact struct {
	Number        string `json:"number,omitempty"`
	UUID          string `json:"uuid,omitempty"`
	Name          string `json:"name,omitempty"`
	ProfileName   string `json:"profile_name,omitempty"`
	ContactName   string `json:"contact_name,omitempty"`
	IsBlocked     bool   `json:"is_blocked,omitempty"`
	MessageExpiry int    `json:"message_expiration_time,omitempty"`
}

// ListContacts lists all contacts for the account.
func (c *SignalClient) ListContacts(ctx context.Context) ([]Contact, error) {
	p := map[string]any{
		"account": c.Account,
	}
	var result []Contact
	if err := c.Call(ctx, "listContacts", p, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Identity represents a contact's identity key.
type Identity struct {
	Number         string `json:"number,omitempty"`
	UUID           string `json:"uuid,omitempty"`
	Fingerprint    string `json:"fingerprint,omitempty"`
	SafetyNumber   string `json:"safety_number,omitempty"`
	TrustLevel     string `json:"trust_level,omitempty"`
	AddedTimestamp int64  `json:"added_timestamp,omitempty"`
}

// ListIdentities lists all known identity keys.
func (c *SignalClient) ListIdentities(ctx context.Context) ([]Identity, error) {
	p := map[string]any{
		"account": c.Account,
	}
	var result []Identity
	if err := c.Call(ctx, "listIdentities", p, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SendReaction sends a reaction to a message.
func (c *SignalClient) SendReaction(ctx context.Context, recipient string, emoji string, targetAuthor string, targetTimestamp int64, remove bool) error {
	p := map[string]any{
		"account":             c.Account,
		"recipient":           []string{recipient},
		"emoji":               emoji,
		"targetAuthor":        targetAuthor,
		"targetTimestamp":     targetTimestamp,
	}
	if remove {
		p["remove"] = true
	}
	return c.Call(ctx, "sendReaction", p, nil)
}

// SendGroupReaction sends a reaction to a group message.
func (c *SignalClient) SendGroupReaction(ctx context.Context, groupID string, emoji string, targetAuthor string, targetTimestamp int64, remove bool) error {
	p := map[string]any{
		"account":         c.Account,
		"groupId":         groupID,
		"emoji":           emoji,
		"targetAuthor":    targetAuthor,
		"targetTimestamp": targetTimestamp,
	}
	if remove {
		p["remove"] = true
	}
	return c.Call(ctx, "sendReaction", p, nil)
}

// SetTyping sends a typing indicator.
func (c *SignalClient) SetTyping(ctx context.Context, recipient string, stop bool) error {
	p := map[string]any{
		"account":   c.Account,
		"recipient": recipient,
		"stop":      stop,
	}
	return c.Call(ctx, "sendTyping", p, nil)
}

// MarkAsRead marks messages as read.
func (c *SignalClient) MarkAsRead(ctx context.Context, recipient string, timestamps []int64) error {
	p := map[string]any{
		"account":          c.Account,
		"recipient":        recipient,
		"targetTimestamp":  timestamps,
	}
	return c.Call(ctx, "sendReceipt", p, nil)
}

// GetUserStatus gets the status of phone numbers.
func (c *SignalClient) GetUserStatus(ctx context.Context, numbers []string) ([]map[string]any, error) {
	p := map[string]any{
		"account":   c.Account,
		"recipient": numbers,
	}
	var result []map[string]any
	if err := c.Call(ctx, "getUserStatus", p, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// UpdateProfile updates the account profile.
func (c *SignalClient) UpdateProfile(ctx context.Context, name, about, aboutEmoji string) error {
	p := map[string]any{
		"account":    c.Account,
	}
	if name != "" {
		p["givenName"] = name
	}
	if about != "" {
		p["about"] = about
	}
	if aboutEmoji != "" {
		p["aboutEmoji"] = aboutEmoji
	}
	return c.Call(ctx, "updateProfile", p, nil)
}

// Version returns the signal-cli version.
func (c *SignalClient) Version(ctx context.Context) (string, error) {
	var result map[string]string
	if err := c.Call(ctx, "version", nil, &result); err != nil {
		return "", err
	}
	return result["version"], nil
}
