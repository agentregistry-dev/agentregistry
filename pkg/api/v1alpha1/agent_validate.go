package v1alpha1

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"k8s.io/utils/ptr"
)

// Validate runs structural validation on the Agent envelope: ObjectMeta
// format + Spec-level rules. No network I/O; ref existence is covered by
// ResolveRefs.
func (a *Agent) Validate() error {
	var errs FieldErrors
	errs = append(errs, ValidateObjectMeta(a.Metadata)...)
	errs = append(errs, validateAgentSpec(&a.Spec)...)
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// ResolveRefs checks every ResourceRef in the Agent's spec exists by
// calling resolver. Returns nil if all refs resolve (or resolver is nil),
// otherwise a FieldErrors listing each dangling ref.
func (a *Agent) ResolveRefs(ctx context.Context, resolver ResolverFunc) error {
	if resolver == nil {
		return nil
	}
	var errs FieldErrors
	ns := a.Metadata.Namespace
	errs = append(errs, resolveResourceRefs(ctx, resolver, ns, "spec.mcpServers", a.Spec.MCPServers, KindMCPServer)...)
	errs = append(errs, resolveResourceRefs(ctx, resolver, ns, "spec.plugins", a.Spec.Plugins, KindPlugin)...)
	errs = append(errs, resolveResourceRefs(ctx, resolver, ns, "spec.skills", a.Spec.Skills, KindSkill)...)
	if a.Spec.Instructions != nil {
		errs = append(errs, resolveResourceRefs(ctx, resolver, ns, "spec.instructions", []ResourceRef{*a.Spec.Instructions}, KindPrompt)...)
	}
	if len(errs) == 0 {
		return nil
	}
	return errs
}

// resolveResourceRefs resolves a slice of resource refs, defaulting Kind to
// defaultKind and Namespace to the agent's namespace before each lookup.
func resolveResourceRefs(ctx context.Context, resolver ResolverFunc, ns, path string, refs []ResourceRef, defaultKind string) FieldErrors {
	var errs FieldErrors
	for i, ref := range refs {
		if ref.Kind == "" {
			ref.Kind = defaultKind
		}
		if ref.Namespace == "" {
			ref.Namespace = ns
		}
		errs = append(errs, resolveRefWith(ctx, resolver, ref, fmt.Sprintf("%s[%d]", path, i))...)
	}
	return errs
}

// validateAgentProtocol checks that protocol is one of the supported values.
func validateAgentProtocol(protocol AgentProtocol) error {
	switch protocol {
	case AgentProtocolA2A, AgentProtocolHTTP, AgentProtocolOpenAIResponses, AgentProtocolAGUI:
		return nil
	default:
		return fmt.Errorf("%w: must be %q, %q, %q, or %q, got %q", ErrInvalidFormat,
			AgentProtocolA2A, AgentProtocolHTTP, AgentProtocolOpenAIResponses, AgentProtocolAGUI, protocol)
	}
}

// validateEndpointPath checks that path is a plain absolute URL path, with no
// host, query, fragment or characters that would need escaping.
func validateEndpointPath(path string) error {
	u, err := url.Parse(path)
	if err != nil || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.EscapedPath() != path {
		return fmt.Errorf("%w: must be an absolute URL path such as \"/agui\", got %q", ErrInvalidFormat, path)
	}
	return nil
}

// endpointRoute identifies where an endpoint is served. Port 0 stands for
// the runtime's default port and an empty path for "/".
type endpointRoute struct {
	port uint16
	path string
}

// validateAgentEndpoints checks spec.source.endpoints: each protocol is
// supported and declared once, paths are plain absolute paths, no two
// endpoints share the same port and path, and spec.source.protocol, when
// also set, names one of the declared endpoints.
func validateAgentEndpoints(src *AgentSource) FieldErrors {
	var errs FieldErrors
	seen := make(map[AgentProtocol]bool, len(src.Endpoints))
	routes := make(map[endpointRoute]AgentProtocol, len(src.Endpoints))
	for i, endpoint := range src.Endpoints {
		path := fmt.Sprintf("spec.source.endpoints[%d]", i)
		if endpoint.Protocol == "" {
			errs.Append(path+".protocol", fmt.Errorf("%w", ErrRequiredField))
		} else if err := validateAgentProtocol(endpoint.Protocol); err != nil {
			errs.Append(path+".protocol", err)
		} else if seen[endpoint.Protocol] {
			errs.Append(path+".protocol", fmt.Errorf("%w: protocol %q is declared more than once", ErrInvalidFormat, endpoint.Protocol))
		}
		seen[endpoint.Protocol] = true
		if endpoint.Path != "" {
			if err := validateEndpointPath(endpoint.Path); err != nil {
				errs.Append(path+".path", err)
				continue
			}
		}
		route := endpointRoute{port: endpoint.Port, path: endpoint.Path}
		if route.path == "" {
			route.path = "/"
		}
		if other, ok := routes[route]; ok {
			errs.Append(path+".path", fmt.Errorf("%w: port and path are already used by the %q endpoint", ErrInvalidFormat, other))
		} else {
			routes[route] = endpoint.Protocol
		}
	}
	if src.Protocol != nil && len(src.Endpoints) > 0 && validateAgentProtocol(*src.Protocol) == nil && !seen[*src.Protocol] {
		errs.Append("spec.source.protocol", fmt.Errorf("%w: %q must be one of the protocols declared in spec.source.endpoints", ErrInvalidFormat, *src.Protocol))
	}
	return errs
}

// validateAgentSpec runs structural checks on AgentSpec. Called by
// Agent.Validate; exported-indirectly so tests can target the spec
// directly when the envelope isn't in hand.
func validateAgentSpec(s *AgentSpec) FieldErrors {
	var errs FieldErrors

	errs.Append("spec.title", validateTitle(s.Title))
	errs.Append("spec.iconUrl", validateIconURL(s.IconURL))
	if s.Source != nil {
		if s.Source.Protocol != nil {
			errs.Append("spec.source.protocol", validateAgentProtocol(ptr.Deref(s.Source.Protocol, AgentProtocol(""))))
		}
		errs = append(errs, validateAgentEndpoints(s.Source)...)
		// Default the primary protocol IN PLACE from the first endpoint so
		// clients that only read spec.source.protocol see the real primary
		// protocol instead of inferring A2A from an omitted field.
		if s.Source.Protocol == nil && len(s.Source.Endpoints) > 0 && s.Source.Endpoints[0].Protocol != "" {
			s.Source.Protocol = ptr.To(s.Source.Endpoints[0].Protocol)
		}
	}

	// Composition refs default their Kind IN PLACE — the deploy-time resolver
	// does no defaulting, so the persisted ref must carry the kind. MCPServers
	// are available to any MCP-capable runtime.
	errs = append(errs, validateResourceRefs("spec.mcpServers", s.MCPServers, KindMCPServer)...)
	errs = append(errs, validateResourceRefs("spec.plugins", s.Plugins, KindPlugin)...)
	errs = append(errs, validateResourceRefs("spec.skills", s.Skills, KindSkill)...)
	if s.Instructions != nil {
		if s.Instructions.Kind == "" {
			s.Instructions.Kind = KindPrompt
		}
		errs = append(errs, validateResourceRefs("spec.instructions", []ResourceRef{*s.Instructions}, KindPrompt)...)
	}

	return errs
}

// validateResourceRefs validates refs and defaults an empty Kind to expectKind
// IN PLACE. The defaulting must persist into the stored spec: the deploy-time
// resolver looks up stores[ref.Kind] with no defaulting of its own, so a ref
// left with an empty Kind would resolve to no store and fail the deploy.
// Slices share their backing array, so mutating refs[i] mutates the caller's
// slice field.
func validateResourceRefs(path string, refs []ResourceRef, expectKind string) FieldErrors {
	var errs FieldErrors
	for i := range refs {
		if refs[i].Kind == "" {
			refs[i].Kind = expectKind
		}
		if refs[i].Kind != expectKind {
			errs.Append(fmt.Sprintf("%s[%d].kind", path, i),
				fmt.Errorf("%w: must be %q, got %q", ErrInvalidRef, expectKind, refs[i].Kind))
		}
		for _, e := range validateRef(refs[i]) {
			errs.Append(fmt.Sprintf("%s[%d].%s", path, i, e.Path), e.Cause)
		}
	}
	return errs
}
