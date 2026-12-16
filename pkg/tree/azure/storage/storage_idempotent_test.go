package storage

import (
	"testing"

	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
	"github.com/stretchr/testify/assert"
)

func TestPostProcess_IsIdempotent(t *testing.T) {
	s := &Storage{
		Accounts: []Account{
			{Resource: resource.Resource{ID: "acc-1"}},
		},
		ManagementPolicies: []ManagementPolicy{
			{
				Resource:         resource.Resource{ID: "mp-1"},
				StorageAccountID: value.New("acc-1", 0, "", nil),
			},
		},
	}

	s.PostProcess()
	mp := s.Accounts[0].Relationships.ManagementPolicy

	s.PostProcess()
	assert.Equal(t, mp, s.Accounts[0].Relationships.ManagementPolicy)
	assert.NotNil(t, mp)
}

func TestPostProcess_LinksTablesAndCustomerManagedKeys(t *testing.T) {
	s := &Storage{
		Accounts: []Account{
			{Resource: resource.Resource{ID: "acc-1"}, Name: value.New("acc", 0, "", nil)},
		},
		Tables: []Table{
			{StorageAccountName: value.New("acc", 0, "", nil)},
		},
		CustomerManagedKeys: []AccountCustomerManagedKey{
			{StorageAccountID: value.New("acc-1", 0, "", nil)},
		},
	}

	s.PostProcess()
	s.PostProcess()
	assert.Same(t, &s.Accounts[0], s.Tables[0].Relationships.Account)
	assert.Same(t, &s.CustomerManagedKeys[0], s.Accounts[0].Relationships.CustomerManagedKey)
	assert.True(t, s.Accounts[0].HasCustomerManagedKey())
}

func TestPostProcess_LinksTablesByAccountID(t *testing.T) {
	s := &Storage{
		Accounts: []Account{
			{Resource: resource.Resource{ID: "acc-1"}, Name: value.New("one", 0, "", nil)},
			{Resource: resource.Resource{ID: "acc-2"}, Name: value.New("two", 0, "", nil)},
		},
		Tables: []Table{
			{StorageAccountID: value.New("acc-2", 0, "", nil)},
			{StorageAccountID: value.New("missing", 0, "", nil), StorageAccountName: value.New("one", 0, "", nil)},
			{},
		},
	}

	s.PostProcess()
	assert.Same(t, &s.Accounts[1], s.Tables[0].Relationships.Account)
	assert.Same(t, &s.Accounts[0], s.Tables[1].Relationships.Account)
	assert.Nil(t, s.Tables[2].Relationships.Account)
}
