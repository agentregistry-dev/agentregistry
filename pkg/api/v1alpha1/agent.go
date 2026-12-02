package v1alpha1

// Agent is the typed envelope for kind=Agent resources.
type Agent struct {
	TypeMeta `json:",inline" yaml:",inline"`
	Metadata ObjectMeta `json:"metadata" yaml:"metadata"`
	Spec     AgentSpec  `json:"spec" yaml:"spec"`
	Status   Status     `json:"status,omitzero" yaml:"status,omitempty"`
}

func init() {
	MustRegisterKind[*Agent, AgentSpec](KindAgent)
}

// AgentSpec is the agent resource's declarative body.
//
// References to other resources (MCP servers) are pure ResourceRefs — no
// inline runtime configuration. To deploy an agent with a specific MCP server
// wired in, define a top-level MCPServer resource and reference it here.
type AgentSpec struct {
	// Core fields.
	Title       string `json:"title,omitempty" yaml:"title,omitempty"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`

	// IconURL is the image a catalog UI shows for this agent. Either an
	// absolute https:// URL or a root-relative path served by the UI.
	IconURL string `json:"iconUrl,omitempty" yaml:"iconUrl,omitempty"`

	// ModelProvider and ModelName are retained for one release so existing
	// Agent resources continue to decode and round-trip without data loss.
	//
	// Deprecated: these fields do not select or configure a runtime model.
	// New and migrated Deployments must use spec.modelRef; distributions may
	// temporarily preserve Deployment MODEL_PROVIDER / MODEL_NAME environment
	// values when modelRef is omitted.
	ModelProvider string `json:"modelProvider,omitempty" yaml:"modelProvider,omitempty" deprecated:"true"`
	ModelName     string `json:"modelName,omitempty" yaml:"modelName,omitempty" deprecated:"true"`

	// Source declares the runnable agent container and its protocol.
	Source *AgentSource `json:"source,omitempty" yaml:"source,omitempty"`

	// Composition — top-level, harness-agnostic references to what the agent
	// is assembled from. The selected Deployment harness materializes what it
	// supports and drops-with-warning the rest (capability matrix). MCPServers
	// flow to harness runtimes and remain available to any other runtime that
	// supports MCP. Each ref's Kind defaults to the field's resource kind; empty
	// Tag means "resolve latest at reference time".
	Plugins      []ResourceRef `json:"plugins,omitempty" yaml:"plugins,omitempty"`
	Skills       []ResourceRef `json:"skills,omitempty" yaml:"skills,omitempty"`
	Instructions *ResourceRef  `json:"instructions,omitempty" yaml:"instructions,omitempty"`
	MCPServers   []ResourceRef `json:"mcpServers,omitempty" yaml:"mcpServers,omitempty"`
}

// HasLegacyModelConfiguration reports whether an Agent still carries the
// one-release compatibility fields. The fields are intentionally
// non-authoritative; callers should use this only for warnings and migration
// inventory.
func (s AgentSpec) HasLegacyModelConfiguration() bool {
	return s.ModelProvider != "" || s.ModelName != ""
}

// AgentSource is the distribution origin of a bring-your-own container agent.
// Harness-based deployments select a compatible harness at Deployment time.
type AgentSource struct {
	// Image is the OCI container image reference that runs the agent.
	// Format: <registry>/<name>:<tag> (e.g. ghcr.io/owner/agent:1.0.0).
	Image string `json:"image,omitempty" yaml:"image,omitempty"`

	// Protocol is the application protocol spoken by the image. When omitted,
	// A2A is inferred as the default. AGUI declares an AG-UI
	// (Agent-User Interaction protocol, https://docs.ag-ui.com) endpoint that
	// streams agent events to user-facing frontends.
	Protocol *AgentProtocol `json:"protocol,omitempty" yaml:"protocol,omitempty" enum:"A2A,HTTP,OpenAIResponses,AGUI"`

	// Endpoints optionally lists every protocol the image serves, with the
	// listen port and path of each one (e.g. A2A on "/" and AG-UI on
	// "/agui"). It is additive to Protocol: when Endpoints is omitted the
	// agent serves Protocol only, and when both are set Protocol must appear
	// in Endpoints and stays the primary protocol. When only Endpoints is
	// set, validation defaults Protocol to the first entry, so readers of
	// Protocol alone always see the primary protocol.
	Endpoints []AgentEndpoint `json:"endpoints,omitempty" yaml:"endpoints,omitempty"`
}

// AgentEndpoint declares one protocol endpoint served by an Agent image.
// Port and Path are relative to the deployed workload; the host is
// constructed at deploy time by the runtime.
type AgentEndpoint struct {
	Protocol AgentProtocol `json:"protocol" yaml:"protocol" enum:"A2A,HTTP,OpenAIResponses,AGUI"`
	// Port is the container listen port (1-65535). Omitted means the
	// runtime's default agent port.
	Port uint16 `json:"port,omitempty" yaml:"port,omitempty"`
	// Path is the HTTP path of the endpoint, e.g. "/agui". Omitted means "/".
	Path string `json:"path,omitempty" yaml:"path,omitempty"`
}

// PrimaryProtocol returns the protocol used to invoke the agent: Protocol
// when set, else the first declared endpoint, else A2A.
func (s *AgentSource) PrimaryProtocol() AgentProtocol {
	switch {
	case s == nil:
		return AgentProtocolA2A
	case s.Protocol != nil:
		return *s.Protocol
	case len(s.Endpoints) > 0:
		return s.Endpoints[0].Protocol
	default:
		return AgentProtocolA2A
	}
}

// EffectiveEndpoints returns the endpoints the agent serves. Agents that
// predate Endpoints yield a single endpoint for their primary protocol, so
// callers can treat every Agent uniformly.
func (s *AgentSource) EffectiveEndpoints() []AgentEndpoint {
	if s != nil && len(s.Endpoints) > 0 {
		return s.Endpoints
	}
	return []AgentEndpoint{{Protocol: s.PrimaryProtocol()}}
}

// HasProtocol reports whether the agent serves the given protocol.
func (s *AgentSource) HasProtocol(protocol AgentProtocol) bool {
	for _, endpoint := range s.EffectiveEndpoints() {
		if endpoint.Protocol == protocol {
			return true
		}
	}
	return false
}

// AgentProtocol is the application protocol exposed by an Agent source.
type AgentProtocol string

const (
	AgentProtocolA2A             AgentProtocol = "A2A"
	AgentProtocolHTTP            AgentProtocol = "HTTP"
	AgentProtocolOpenAIResponses AgentProtocol = "OpenAIResponses"
	AgentProtocolAGUI            AgentProtocol = "AGUI"
)
