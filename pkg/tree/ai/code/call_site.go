package code

import "sort"

// CallSite is a flat summary of one ModelCall, joined to its Client, for
// readers that list call sites rather than evaluate them, such as the PR
// comment. It holds plain values, so it can be compared and copied without the
// tree.
type CallSite struct {
	// Address is the call's address. It is the call's identity across scans:
	// it is built from the file, the enclosing scope, the operation and the
	// call's position among same-operation calls in that scope, and leaves out
	// the line, so a call that only moves keeps it.
	Address string

	// Filename is the file the call is in, relative to the repo root, and
	// StartLine the line the call starts on. Both are empty when the call has
	// no source range.
	Filename  string
	StartLine int64

	// SDK and Operation are the call's SDK and method, e.g. "anthropic" and
	// "messages.create".
	SDK       string
	Operation string

	// Provider and Channel come from the call's Client: who the call is sent
	// to, and the route it takes. Provider is empty and Channel is
	// ChannelUnknown when the call has no client or the client doesn't say.
	Provider string
	Channel  Channel

	// Model is the model ID the call uses, as written. It is empty when the
	// model couldn't be resolved; see Resolved.
	Model string

	// ModelFilename and ModelStartLine are where the model is set, which may
	// be another file from the call, such as a .env file or a settings module.
	// For an unresolved model they point at the expression that couldn't be
	// resolved. Both are empty when the parser gave the model no source range.
	ModelFilename  string
	ModelStartLine int64

	// ModelSource is how the model was resolved, e.g. "literal", "env:<NAME>"
	// or "unresolved". ModelExpression is the raw expression the model is
	// passed as, e.g. "settings.model", which is what to show when the model
	// couldn't be resolved.
	ModelSource     string
	ModelExpression string

	// Resolved is whether the parser resolved the call's model. An unresolved
	// model, such as one read from an env var that is set nowhere, is an
	// empty ModelID with flag.Synthetic. Read this, not ModelSource: an
	// unresolved env var keeps ModelSource "env:<NAME>".
	Resolved bool
}

// CallSites returns a CallSite for each of the code's ModelCalls, sorted by
// file, line and address. It finds each call's Client by ClientID, so it
// doesn't depend on PostProcess having run.
func (c *Code) CallSites() []CallSite {
	if len(c.ModelCalls) == 0 {
		return nil
	}

	clients := make(map[string]*Client, len(c.Clients))
	for i := range c.Clients {
		clients[c.Clients[i].ID] = &c.Clients[i]
	}

	sites := make([]CallSite, 0, len(c.ModelCalls))
	for i := range c.ModelCalls {
		call := &c.ModelCalls[i]
		site := CallSite{
			SDK:             call.SDK.Value(),
			Operation:       call.Operation.Value(),
			Model:           call.ModelID.Value(),
			ModelSource:     call.ModelSource.Value(),
			ModelExpression: call.ModelExpression.Value(),
			Resolved:        !call.ModelID.IsEmpty() && !call.ModelID.IsSynthetic(),
		}
		if addr := call.Definition.Address; addr != nil {
			site.Address = addr.String()
		}
		if src := call.Definition.SourceRange; src != nil {
			site.Filename = src.GetFilename()
			site.StartLine = src.GetStartLine()
		}
		if src := call.ModelID.Source(); src != nil {
			site.ModelFilename = src.GetFilename()
			site.ModelStartLine = src.GetStartLine()
		}
		if id := call.ClientID.Value(); id != "" {
			if client, ok := clients[id]; ok {
				site.Provider = client.Provider.Value()
				if site.Provider == "" {
					// A tree from a parser that predates Provider, decoded
					// without PostProcess, only has Gateway.
					site.Provider = client.Gateway.Value()
				}
				site.Channel = client.Channel.Value()
			}
		}
		sites = append(sites, site)
	}

	sort.SliceStable(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		if a.StartLine != b.StartLine {
			return a.StartLine < b.StartLine
		}
		return a.Address < b.Address
	})
	return sites
}
