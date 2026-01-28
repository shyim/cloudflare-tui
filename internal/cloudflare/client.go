package cloudflare

import (
	"context"

	"github.com/cloudflare/cloudflare-go"
)

// Client wraps the Cloudflare API client
type Client struct {
	api *cloudflare.API
}

// NewClient creates a new Cloudflare API client
func NewClient(token string) (*Client, error) {
	api, err := cloudflare.NewWithAPIToken(token)
	if err != nil {
		return nil, err
	}
	return &Client{api: api}, nil
}

// Zone represents a DNS zone
type Zone struct {
	ID     string
	Name   string
	Status string
	Paused bool
}

// DNSRecord represents a DNS record
type DNSRecord struct {
	ID       string
	Type     string
	Name     string
	Content  string
	TTL      int
	Proxied  bool
	Priority *uint16
	Comment  string
}

// ListZones returns all zones for the account
func (c *Client) ListZones(ctx context.Context) ([]Zone, error) {
	zones, err := c.api.ListZones(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]Zone, len(zones))
	for i, z := range zones {
		result[i] = Zone{
			ID:     z.ID,
			Name:   z.Name,
			Status: z.Status,
			Paused: z.Paused,
		}
	}
	return result, nil
}

// ListDNSRecords returns all DNS records for a zone
func (c *Client) ListDNSRecords(ctx context.Context, zoneID string) ([]DNSRecord, error) {
	records, _, err := c.api.ListDNSRecords(ctx, cloudflare.ZoneIdentifier(zoneID), cloudflare.ListDNSRecordsParams{})
	if err != nil {
		return nil, err
	}

	result := make([]DNSRecord, len(records))
	for i, r := range records {
		result[i] = DNSRecord{
			ID:       r.ID,
			Type:     r.Type,
			Name:     r.Name,
			Content:  r.Content,
			TTL:      r.TTL,
			Proxied:  *r.Proxied,
			Priority: r.Priority,
			Comment:  r.Comment,
		}
	}
	return result, nil
}

// CreateDNSRecord creates a new DNS record
func (c *Client) CreateDNSRecord(ctx context.Context, zoneID string, record DNSRecord) (*DNSRecord, error) {
	params := cloudflare.CreateDNSRecordParams{
		Type:    record.Type,
		Name:    record.Name,
		Content: record.Content,
		TTL:     record.TTL,
		Proxied: &record.Proxied,
		Comment: record.Comment,
	}
	if record.Priority != nil {
		params.Priority = record.Priority
	}

	r, err := c.api.CreateDNSRecord(ctx, cloudflare.ZoneIdentifier(zoneID), params)
	if err != nil {
		return nil, err
	}

	return &DNSRecord{
		ID:       r.ID,
		Type:     r.Type,
		Name:     r.Name,
		Content:  r.Content,
		TTL:      r.TTL,
		Proxied:  *r.Proxied,
		Priority: r.Priority,
		Comment:  r.Comment,
	}, nil
}

// UpdateDNSRecord updates an existing DNS record
func (c *Client) UpdateDNSRecord(ctx context.Context, zoneID string, record DNSRecord) (*DNSRecord, error) {
	comment := record.Comment
	params := cloudflare.UpdateDNSRecordParams{
		ID:      record.ID,
		Type:    record.Type,
		Name:    record.Name,
		Content: record.Content,
		TTL:     record.TTL,
		Proxied: &record.Proxied,
		Comment: &comment,
	}
	if record.Priority != nil {
		params.Priority = record.Priority
	}

	r, err := c.api.UpdateDNSRecord(ctx, cloudflare.ZoneIdentifier(zoneID), params)
	if err != nil {
		return nil, err
	}

	return &DNSRecord{
		ID:       r.ID,
		Type:     r.Type,
		Name:     r.Name,
		Content:  r.Content,
		TTL:      r.TTL,
		Proxied:  *r.Proxied,
		Priority: r.Priority,
		Comment:  r.Comment,
	}, nil
}

// DeleteDNSRecord deletes a DNS record
func (c *Client) DeleteDNSRecord(ctx context.Context, zoneID, recordID string) error {
	return c.api.DeleteDNSRecord(ctx, cloudflare.ZoneIdentifier(zoneID), recordID)
}
