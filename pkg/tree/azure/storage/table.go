package storage

import (
	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
)

type Table struct {
	resource.Resource  `tree:"-"`
	StorageAccountName value.String `tree:"storage_account_name"`
	StorageAccountID   value.String `tree:"storage_account_id"`

	Relationships TableRelationships `tree:"-"`
}

type TableRelationships struct {
	Account *Account
}
