package provider

import (
    "dns/models"
)

type Provider interface {
    Create(domain, target, recordType string, ttl int) (error)
    Update(domain, target, recordType string, ttl int) (error)
    Delete(domain string) (error)
    Query(domain string) (*models.DNSRecord, error)
    QueryAll(domain string) ([]*models.DomainDNSRecords, error)
}