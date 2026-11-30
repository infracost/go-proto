package code

import "sort"

// CallSite is a flat summary of one ModelCall, joined to its Client, for
// readers that list call sites rather than evaluate them, such as the PR
// comment. It holds plain values, so it can be compared and copied without the
// tree.
type CallSite struct {
	// Address is the call's address, as the parser builds it. It leaves out
	// the line, so it is stable across edits that don't add, remove or
	// reorder same-operation calls in the same scope.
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

	// Model is the model ID the call uses, as written. It is set only when
	// Resolved is true.
	Model string

	// ModelFilename and ModelStartLine are where the model is set, which may
	// be another file from the call, such as a .env file or a settings module.
	// For an unresolved model with no such place, they point at the
	// expression the model is passed as. Both are empty when the parser gave
	// neither a source range.
	ModelFilename  string
	ModelStartLine int64

	// ModelSource is how the model was resolved, e.g. "literal", "env:<NAME>"
	// or "unresolved". ModelExpression is the raw expression the model is
	// passed as, e.g. "settings.model", which is what to show when the model
	// couldn't be resolved.
	ModelSource     string
	ModelExpression string

	// Resolved is whether the parser resolved the call's model to an ID. It
	// is false for both of the package's other states: a call that doesn't set
	// a model (an empty ModelID with no flags), and a model the parser
	// couldn't work out (flag.Synthetic, such as an env var that is set
	// nowhere). Either way, nothing can check the call's model. Read this, not
	// ModelSource: an unresolved env var keeps ModelSource "env:<NAME>".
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
			ModelSource:     call.ModelSource.Value(),
			ModelExpression: call.ModelExpression.Value(),
			Resolved:        !call.ModelID.IsEmpty() && !call.ModelID.IsSynthetic(),
		}
		if site.Resolved {
			site.Model = call.ModelID.Value()
		}
		if addr := call.Definition.Address; addr != nil {
			site.Address = addr.String()
		}
		if src := call.Definition.SourceRange; src != nil {
			site.Filename = src.GetFilename()
			site.StartLine = src.GetStartLine()
		}
		src := call.ModelID.Source()
		if src == nil && !site.Resolved {
			// The parser gives an unresolved model a source range only on some
			// paths, but always gives its expression one.
			src = call.ModelExpression.Source()
		}
		if src != nil {
			site.ModelFilename = src.GetFilename()
			site.ModelStartLine = src.GetStartLine()
		}
		if id := call.ClientID.Value(); id != "" {
			if client, ok := clients[id]; ok {
				site.Channel = client.Channel.Value()
				site.Provider = client.Provider.Value()
				if site.Provider == "" && site.Channel == ChannelProxy {
					// A tree from a parser that predates Provider, decoded
					// without PostProcess, only has Gateway. PostProcess copies
					// it for proxies only.
					site.Provider = client.Gateway.Value()
				}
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
