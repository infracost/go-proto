package storage

type Storage struct {
	Shares              []Share                     `tree:"shares"`
	Queues              []Queue                     `tree:"queues"`
	Accounts            []Account                   `tree:"accounts"`
	ManagementPolicies  []ManagementPolicy          `tree:"management_policies"`
	Tables              []Table                     `tree:"tables"`
	CustomerManagedKeys []AccountCustomerManagedKey `tree:"customer_managed_keys"`
}

func (s *Storage) PostProcess() {
	// Reset relationships this method writes to so PostProcess is idempotent.
	for i := range s.Accounts {
		s.Accounts[i].Relationships.ManagementPolicy = nil
		s.Accounts[i].Relationships.CustomerManagedKey = nil
	}
	for i := range s.Tables {
		s.Tables[i].Relationships.Account = nil
	}

	// Link queues to accounts by StorageAccountName
	for i, queue := range s.Queues {
		for j := range s.Accounts {
			if queue.StorageAccountName.Value() == s.Accounts[j].Name.Value() {
				s.Queues[i].AccountReplicationType = s.Accounts[j].AccountReplicationType
				s.Queues[i].AccountKind = s.Accounts[j].AccountKind
				s.Queues[i].AccountTier = s.Accounts[j].AccountTier
				break
			}
		}
	}

	// Link shares to accounts by StorageAccountName
	for i, share := range s.Shares {
		for j := range s.Accounts {
			if share.StorageAccountName.Value() == s.Accounts[j].Name.Value() {
				s.Shares[i].AccountReplicationType = s.Accounts[j].AccountReplicationType
				s.Shares[i].AccountKind = s.Accounts[j].AccountKind
				s.Shares[i].AccountTier = s.Accounts[j].AccountTier
				break
			}
		}
	}

	// Link management policies to accounts by StorageAccountID
	for i, policy := range s.ManagementPolicies {
		for j := range s.Accounts {
			if policy.StorageAccountID.Value() == s.Accounts[j].ID {
				s.Accounts[j].Relationships.ManagementPolicy = &s.ManagementPolicies[i]
				break
			}
		}
	}

	for i, key := range s.CustomerManagedKeys {
		for j := range s.Accounts {
			if key.StorageAccountID.Value() == s.Accounts[j].ID {
				s.Accounts[j].Relationships.CustomerManagedKey = &s.CustomerManagedKeys[i]
				break
			}
		}
	}

	for i := range s.Tables {
		s.Tables[i].Relationships.Account = s.tableAccount(&s.Tables[i])
	}
}

func (s *Storage) tableAccount(t *Table) *Account {
	if id := t.StorageAccountID.Value(); id != "" {
		for j := range s.Accounts {
			if s.Accounts[j].ID == id {
				return &s.Accounts[j]
			}
		}
	}
	if name := t.StorageAccountName.Value(); name != "" {
		for j := range s.Accounts {
			if s.Accounts[j].Name.Value() == name {
				return &s.Accounts[j]
			}
		}
	}
	return nil
}
