package v1alpha1

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testRuntimeType = "TestRuntime"

func init() {
	KnownRuntimeTypes[testRuntimeType] = struct{}{}
}

// Helper: extract field paths from a Validate() result so tests can
// assert on "which fields failed" rather than on full error messages.
func failedFields(t *testing.T, err error) []string {
	t.Helper()
	if err == nil {
		return nil
	}
	var fe FieldErrors
	require.ErrorAs(t, err, &fe, "expected FieldErrors, got %T: %v", err, err)
	paths := make([]string, len(fe))
	for i, e := range fe {
		paths[i] = e.Path
	}
	return paths
}

// -----------------------------------------------------------------------------
// ObjectMeta
// -----------------------------------------------------------------------------

func TestValidateObjectMeta_OK(t *testing.T) {
	m := ObjectMeta{Namespace: "default", Name: "alice"}
	require.Empty(t, ValidateObjectMeta(m))
}

func TestValidateObjectMeta_RejectsMissing(t *testing.T) {
	errs := ValidateObjectMeta(ObjectMeta{})
	paths := make([]string, len(errs))
	for i, e := range errs {
		paths[i] = e.Path
	}
	require.Contains(t, paths, "metadata.namespace")
	require.Contains(t, paths, "metadata.name")
}

func TestValidateObjectMeta_RejectsBadNamespace(t *testing.T) {
	for _, bad := range []string{"UPPER", "has spaces", "has_underscore", "ai.exa/exa", "-leading", "trailing-"} {
		errs := ValidateObjectMeta(ObjectMeta{Namespace: bad, Name: "x"})
		require.NotEmpty(t, errs, "namespace %q should be invalid", bad)
	}
}

func TestValidateObjectMeta_RejectsNonDNSSubdomainName(t *testing.T) {
	// metadata.name across every kind must be DNS-1123 subdomain form.
	for _, bad := range []string{"ai.exa/exa", "UPPER", "has_underscore", "name with space", "-leading", "trailing-", "..double-dot", "trailing-dot."} {
		errs := ValidateObjectMeta(ObjectMeta{Namespace: "default", Name: bad})
		require.NotEmpty(t, errs, "name %q should be invalid", bad)
	}
}

func TestValidateObjectMeta_AcceptsDottedName(t *testing.T) {
	// DNS-1123 subdomain allows dot-separated segments (reverse-DNS style).
	for _, ok := range []string{"a", "foo", "foo-bar", "io.example", "io.example.app", "mcp.fetch.v1"} {
		errs := ValidateObjectMeta(ObjectMeta{Namespace: "default", Name: ok})
		require.Empty(t, errs, "name %q should be valid: %v", ok, errs)
	}
}

func TestValidateObjectMeta_RejectsBadLabelKey(t *testing.T) {
	errs := ValidateObjectMeta(ObjectMeta{
		Namespace: "default", Name: "x",
		Labels: map[string]string{"has spaces": "v"},
	})
	require.NotEmpty(t, errs)
}

// -----------------------------------------------------------------------------
// AgentSpec
// -----------------------------------------------------------------------------

func TestAgentValidate_OK(t *testing.T) {
	a := &Agent{
		TypeMeta: TypeMeta{APIVersion: GroupVersion, Kind: KindAgent},
		Metadata: ObjectMeta{Namespace: "default", Name: "alice"},
		Spec: AgentSpec{
			Title: "Alice",
			MCPServers: []ResourceRef{
				{Kind: KindMCPServer, Name: "tools", Tag: "v1"},
			},
		},
	}
	require.NoError(t, a.Validate())
}

func TestAgentValidate_RejectsWrongRefKind(t *testing.T) {
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "a"},
		Spec: AgentSpec{
			MCPServers: []ResourceRef{{Kind: KindSkill, Name: "wrong", Tag: "v1"}},
		},
	}
	paths := failedFields(t, a.Validate())
	require.Contains(t, paths, "spec.mcpServers[0].kind")
}

func TestAgentValidate_AcceptsBlankOptionalFields(t *testing.T) {
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "minimal"},
		Spec:     AgentSpec{}, // everything blank
	}
	require.NoError(t, a.Validate())
}

func TestAgentValidate_Protocol(t *testing.T) {
	tests := []struct {
		name     string
		protocol *AgentProtocol
		wantErr  bool
	}{
		{name: "omitted defaults at consumption"},
		{name: "A2A", protocol: new(AgentProtocolA2A)},
		{name: "HTTP", protocol: new(AgentProtocolHTTP)},
		{name: "OpenAI Responses", protocol: new(AgentProtocolOpenAIResponses)},
		{name: "AG-UI", protocol: new(AgentProtocolAGUI)},
		{name: "reject hyphenated AG-UI", protocol: new(AgentProtocol("AG-UI")), wantErr: true},
		{name: "reject empty", protocol: new(AgentProtocol("")), wantErr: true},
		{name: "reject lowercase", protocol: new(AgentProtocol("http")), wantErr: true},
		{name: "reject unknown", protocol: new(AgentProtocol("GRPC")), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &Agent{
				Metadata: ObjectMeta{Namespace: "default", Name: "protocol-agent"},
				Spec:     AgentSpec{Source: &AgentSource{Protocol: tt.protocol}},
			}
			err := agent.Validate()
			if tt.wantErr {
				require.Error(t, err)
				require.Contains(t, failedFields(t, err), "spec.source.protocol")
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAgentValidate_Endpoints(t *testing.T) {
	a2a := AgentProtocolA2A
	agui := AgentProtocolAGUI
	tests := []struct {
		name      string
		protocol  *AgentProtocol
		endpoints []AgentEndpoint
		wantField string
	}{
		{name: "legacy protocol only", protocol: &a2a},
		{
			name:     "A2A and AG-UI with primary protocol",
			protocol: &a2a,
			endpoints: []AgentEndpoint{
				{Protocol: AgentProtocolA2A, Port: 8080},
				{Protocol: AgentProtocolAGUI, Port: 8080, Path: "/agui"},
			},
		},
		{
			name:      "endpoints without protocol",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "/"}},
		},
		{
			name:      "protocol missing from endpoints",
			protocol:  &agui,
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolA2A}},
			wantField: "spec.source.protocol",
		},
		{
			name:      "invalid protocol with endpoints",
			protocol:  new(AgentProtocol("GRPC")),
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolA2A}},
			wantField: "spec.source.protocol",
		},
		{
			name:      "endpoint protocol required",
			endpoints: []AgentEndpoint{{Path: "/agui"}},
			wantField: "spec.source.endpoints[0].protocol",
		},
		{
			name:      "endpoint protocol unknown",
			endpoints: []AgentEndpoint{{Protocol: "AG-UI"}},
			wantField: "spec.source.endpoints[0].protocol",
		},
		{
			name:      "duplicate protocol",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI}, {Protocol: AgentProtocolAGUI, Path: "/v2"}},
			wantField: "spec.source.endpoints[1].protocol",
		},
		{
			name:      "relative path",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "agui"}},
			wantField: "spec.source.endpoints[0].path",
		},
		{
			name:      "path with query",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "/agui?token=x"}},
			wantField: "spec.source.endpoints[0].path",
		},
		{
			name:      "path with fragment",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "/agui#x"}},
			wantField: "spec.source.endpoints[0].path",
		},
		{
			name:      "path with whitespace",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "/ agui"}},
			wantField: "spec.source.endpoints[0].path",
		},
		{
			name:      "path with host",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolAGUI, Path: "//evil.example/agui"}},
			wantField: "spec.source.endpoints[0].path",
		},
		{
			name:      "same default route",
			endpoints: []AgentEndpoint{{Protocol: AgentProtocolA2A}, {Protocol: AgentProtocolAGUI}},
			wantField: "spec.source.endpoints[1].path",
		},
		{
			name: "same explicit route",
			endpoints: []AgentEndpoint{
				{Protocol: AgentProtocolA2A, Port: 8080, Path: "/"},
				{Protocol: AgentProtocolAGUI, Port: 8080},
			},
			wantField: "spec.source.endpoints[1].path",
		},
		{
			name: "same path on different ports",
			endpoints: []AgentEndpoint{
				{Protocol: AgentProtocolA2A, Port: 8080},
				{Protocol: AgentProtocolAGUI, Port: 9000},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agent := &Agent{
				Metadata: ObjectMeta{Namespace: "default", Name: "endpoints-agent"},
				Spec:     AgentSpec{Source: &AgentSource{Protocol: tt.protocol, Endpoints: tt.endpoints}},
			}
			err := agent.Validate()
			if tt.wantField != "" {
				require.Error(t, err)
				require.Contains(t, failedFields(t, err), tt.wantField)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestAgentValidate_DefaultsProtocolFromEndpoints(t *testing.T) {
	agent := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "agui-agent"},
		Spec: AgentSpec{Source: &AgentSource{Endpoints: []AgentEndpoint{
			{Protocol: AgentProtocolAGUI, Path: "/agui"},
			{Protocol: AgentProtocolA2A},
		}}},
	}
	require.NoError(t, agent.Validate())
	require.NotNil(t, agent.Spec.Source.Protocol)
	require.Equal(t, AgentProtocolAGUI, *agent.Spec.Source.Protocol)

	legacy := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "legacy-agent"},
		Spec:     AgentSpec{Source: &AgentSource{Image: "ghcr.io/acme/agent:1.0.0"}},
	}
	require.NoError(t, legacy.Validate())
	require.Nil(t, legacy.Spec.Source.Protocol, "agents without endpoints keep an omitted protocol")
}

func TestAgentSource_EffectiveEndpoints(t *testing.T) {
	a2a := AgentProtocolA2A
	agui := AgentProtocolAGUI
	tests := []struct {
		name        string
		source      *AgentSource
		wantPrimary AgentProtocol
		want        []AgentEndpoint
	}{
		{
			name:        "nil source defaults to A2A",
			wantPrimary: AgentProtocolA2A,
			want:        []AgentEndpoint{{Protocol: AgentProtocolA2A}},
		},
		{
			name:        "omitted protocol defaults to A2A",
			source:      &AgentSource{Image: "ghcr.io/acme/agent:1.0.0"},
			wantPrimary: AgentProtocolA2A,
			want:        []AgentEndpoint{{Protocol: AgentProtocolA2A}},
		},
		{
			name:        "legacy protocol",
			source:      &AgentSource{Protocol: &agui},
			wantPrimary: AgentProtocolAGUI,
			want:        []AgentEndpoint{{Protocol: AgentProtocolAGUI}},
		},
		{
			name: "first endpoint is primary",
			source: &AgentSource{Endpoints: []AgentEndpoint{
				{Protocol: AgentProtocolAGUI, Path: "/agui"},
				{Protocol: AgentProtocolA2A},
			}},
			wantPrimary: AgentProtocolAGUI,
			want: []AgentEndpoint{
				{Protocol: AgentProtocolAGUI, Path: "/agui"},
				{Protocol: AgentProtocolA2A},
			},
		},
		{
			name: "protocol wins over endpoint order",
			source: &AgentSource{Protocol: &a2a, Endpoints: []AgentEndpoint{
				{Protocol: AgentProtocolAGUI, Path: "/agui"},
				{Protocol: AgentProtocolA2A},
			}},
			wantPrimary: AgentProtocolA2A,
			want: []AgentEndpoint{
				{Protocol: AgentProtocolAGUI, Path: "/agui"},
				{Protocol: AgentProtocolA2A},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantPrimary, tt.source.PrimaryProtocol())
			require.Equal(t, tt.want, tt.source.EffectiveEndpoints())
		})
	}

	source := &AgentSource{Endpoints: []AgentEndpoint{{Protocol: AgentProtocolA2A}}}
	source.EffectiveEndpoints()[0].Path = "/changed"
	require.Empty(t, source.Endpoints[0].Path, "EffectiveEndpoints must return a copy")
}

func TestAgentValidate_AccumulatesErrors(t *testing.T) {
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "a"},
		Spec: AgentSpec{
			Title: "   ", // whitespace only
		},
	}
	paths := failedFields(t, a.Validate())
	require.Contains(t, paths, "spec.title")
}

// iconURLCases is the shared table for spec.iconUrl. Every kind that exposes
// the field funnels through the same validateIconURL rule, so each kind's test
// reuses these cases to prove its own wiring rather than restating the rule.
var iconURLCases = []struct {
	name    string
	iconURL string
	wantErr bool
}{
	{"empty", "", false},
	{"absolute https", "https://example.com/icons/icon.svg", false},
	{"root-relative path", "/catalog-covers/icon.svg", false},
	{"plain http", "http://example.com/icons/icon.svg", true},
	{"javascript scheme", "javascript:alert(1)", true},
	{"data scheme", "data:image/svg+xml;base64,PHN2Zy8+", true},
	{"scheme-relative", "//example.com/icons/icon.svg", true},
	{"bare path", "catalog-covers/icon.svg", true},
}

func TestAgentValidate_IconURL(t *testing.T) {
	for _, tc := range iconURLCases {
		t.Run(tc.name, func(t *testing.T) {
			a := &Agent{
				Metadata: ObjectMeta{Namespace: "default", Name: "a"},
				Spec:     AgentSpec{IconURL: tc.iconURL},
			}
			err := a.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Contains(t, failedFields(t, err), "spec.iconUrl")
		})
	}
}

func TestAgentResolveRefs_OK(t *testing.T) {
	resolver := func(ctx context.Context, ref ResourceRef) error { return nil }
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "a"},
		Spec: AgentSpec{
			MCPServers: []ResourceRef{{Kind: KindMCPServer, Name: "tools", Tag: "v1"}},
		},
	}
	require.NoError(t, a.ResolveRefs(context.Background(), resolver))
}

func TestAgentResolveRefs_ReportsDangling(t *testing.T) {
	resolver := func(ctx context.Context, ref ResourceRef) error {
		if ref.Name == "missing" {
			return ErrDanglingRef
		}
		return nil
	}
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "default", Name: "a", Tag: "v1"},
		Spec: AgentSpec{
			MCPServers: []ResourceRef{
				{Kind: KindMCPServer, Name: "tools", Tag: "v1"},
				{Kind: KindMCPServer, Name: "missing", Tag: "v1"},
			},
		},
	}
	err := a.ResolveRefs(context.Background(), resolver)
	require.Error(t, err)
	require.Contains(t, err.Error(), "spec.mcpServers[1]")
}

func TestAgentResolveRefs_InheritsNamespace(t *testing.T) {
	var seen []ResourceRef
	resolver := func(ctx context.Context, ref ResourceRef) error {
		seen = append(seen, ref)
		return nil
	}
	a := &Agent{
		Metadata: ObjectMeta{Namespace: "team-a", Name: "a", Tag: "v1"},
		Spec: AgentSpec{
			MCPServers: []ResourceRef{
				// blank namespace should inherit Agent's "team-a"
				{Kind: KindMCPServer, Name: "local-tools", Tag: "v1"},
				// explicit namespace sticks
				{Kind: KindMCPServer, Namespace: "shared", Name: "common", Tag: "v1"},
			},
		},
	}
	require.NoError(t, a.ResolveRefs(context.Background(), resolver))
	require.Len(t, seen, 2)
	require.Equal(t, "team-a", seen[0].Namespace)
	require.Equal(t, "shared", seen[1].Namespace)
}

func TestAgentResolveRefs_NilResolverIsNoOp(t *testing.T) {
	a := &Agent{Metadata: ObjectMeta{Namespace: "default", Name: "a"}}
	require.NoError(t, a.ResolveRefs(context.Background(), nil))
}

// -----------------------------------------------------------------------------
// DeploymentSpec
// -----------------------------------------------------------------------------

func TestDeploymentValidate_OK(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:    ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef:   ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			DesiredState: DesiredStateDeployed,
		},
	}
	require.NoError(t, d.Validate())
}

func TestDeploymentValidate_HarnessSelectionDefaultsModelRef(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "agentcore"},
			Harness: &DeploymentHarness{
				Type:           "claude-code",
				PermissionMode: "acceptEdits",
			},
		},
	}
	require.NoError(t, d.Validate())
	require.Equal(t, &ModelRef{Name: DefaultModelName}, d.Spec.ModelRef)
}

func TestDeploymentValidate_ModelRef(t *testing.T) {
	tests := []struct {
		name       string
		targetKind string
		modelRef   *ModelRef
		harness    *DeploymentHarness
		wantFields []string
	}{
		{
			name: "omitted",
		},
		{
			name:    "omitted for harness deployment defaults",
			harness: &DeploymentHarness{Type: "claude-code"},
		},
		{
			name:       "omitted for MCPServer deployment",
			targetKind: KindMCPServer,
		},
		{
			name:       "supplied for MCPServer deployment",
			targetKind: KindMCPServer,
			modelRef:   &ModelRef{Name: "claude-opus-4-8"},
		},
		{
			name:     "same namespace",
			modelRef: &ModelRef{Name: "claude-opus-4-8"},
		},
		{
			name:     "explicit namespace",
			modelRef: &ModelRef{Namespace: "models", Name: "claude-opus-4-8"},
		},
		{
			name:     "pinned tag",
			modelRef: &ModelRef{Name: "claude-opus-4-8", Tag: "approved-v1"},
		},
		{
			name:       "missing name",
			modelRef:   &ModelRef{Namespace: "models"},
			wantFields: []string{"spec.modelRef.name"},
		},
		{
			name:       "invalid name",
			modelRef:   &ModelRef{Name: "Not Valid"},
			wantFields: []string{"spec.modelRef.name"},
		},
		{
			name:       "invalid namespace",
			modelRef:   &ModelRef{Namespace: "Bad Namespace", Name: "claude-opus-4-8"},
			wantFields: []string{"spec.modelRef.namespace"},
		},
		{
			name:       "invalid tag",
			modelRef:   &ModelRef{Name: "claude-opus-4-8", Tag: "not a tag"},
			wantFields: []string{"spec.modelRef.tag"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			targetKind := tt.targetKind
			if targetKind == "" {
				targetKind = KindAgent
			}
			d := &Deployment{
				Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
				Spec: DeploymentSpec{
					TargetRef:  ResourceRef{Kind: targetKind, Name: "alice", Tag: "stable"},
					RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "agentcore"},
					ModelRef:   tt.modelRef,
					Harness:    tt.harness,
				},
			}
			require.ElementsMatch(t, tt.wantFields, failedFields(t, d.Validate()))
		})
	}
}

func TestDeploymentValidate_RejectsHarnessSelectionWithoutType(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "agentcore"},
			ModelRef:   &ModelRef{Name: "claude-opus-4-8"},
			Harness:    &DeploymentHarness{},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.harness.type")
}

func TestDeploymentValidate_RejectsHarnessSelectionForMCPServer(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindMCPServer, Name: "weather", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "agentcore"},
			Harness:    &DeploymentHarness{Type: "claude-code"},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.harness")
}

func TestDeploymentValidate_RejectsBadTargetKind(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindSkill, Name: "skill", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.targetRef.kind")
}

func TestDeploymentValidate_RejectsBadRuntimeKind(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindAgent, Name: "nope"},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.runtimeRef.kind")
}

func TestDeploymentValidate_RejectsBadDesiredState(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:    ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef:   ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			DesiredState: "running",
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.desiredState")
}

func TestDeploymentValidate_DeploymentRefsOK(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "agent-prod"},
		Spec: DeploymentSpec{
			TargetRef:    ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef:   ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			DesiredState: DesiredStateDeployed,
			DeploymentRefs: []DeploymentRef{
				{Name: "weather-mcp-prod"},
				{Namespace: "tools", Name: "fs-mcp-prod"},
			},
		},
	}
	require.NoError(t, d.Validate())
}

func TestDeploymentValidate_DeploymentRefsRejectMissingName(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "agent-prod"},
		Spec: DeploymentSpec{
			TargetRef:      ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef:     ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			DeploymentRefs: []DeploymentRef{{Namespace: "tools"}}, // missing Name
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.deploymentRefs[0].name")
}

func TestDeploymentValidate_DeploymentRefsRejectBadNamespace(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "agent-prod"},
		Spec: DeploymentSpec{
			TargetRef:      ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef:     ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			DeploymentRefs: []DeploymentRef{{Namespace: "Bad NS", Name: "ok"}},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.deploymentRefs[0].namespace")
}

// Deployment.spec.targetRef may omit tag; reference resolution treats blank as
// the literal "latest" tag.
func TestDeploymentValidate_AllowsEmptyTargetRefTag(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
		},
	}
	require.NoError(t, d.Validate())
}

func TestDeploymentValidate_RejectsBadTargetRefTag(t *testing.T) {
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "bad tag"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
		},
	}
	paths := failedFields(t, d.Validate())
	require.Contains(t, paths, "spec.targetRef.tag")
}

func TestDeploymentResolveRefs_InheritsNamespace(t *testing.T) {
	var seen []ResourceRef
	resolver := func(ctx context.Context, ref ResourceRef) error {
		seen = append(seen, ref)
		return nil
	}
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "team-b", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
		},
	}
	require.NoError(t, d.ResolveRefs(context.Background(), resolver))
	require.Len(t, seen, 2)
	require.Equal(t, "team-b", seen[0].Namespace)
	require.Equal(t, "team-b", seen[1].Namespace)
}

func TestDeploymentResolveRefs_ModelRef(t *testing.T) {
	tests := []struct {
		name          string
		modelRef      ModelRef
		wantNamespace string
		wantTag       string
	}{
		{
			name:          "inherits deployment namespace",
			modelRef:      ModelRef{Name: "claude-opus-4-8"},
			wantNamespace: "team-b",
		},
		{
			name:          "preserves explicit namespace",
			modelRef:      ModelRef{Namespace: "models", Name: "claude-opus-4-8"},
			wantNamespace: "models",
		},
		{
			name:          "preserves pinned tag",
			modelRef:      ModelRef{Name: "claude-opus-4-8", Tag: "approved-v1"},
			wantNamespace: "team-b",
			wantTag:       "approved-v1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen []ResourceRef
			resolver := func(_ context.Context, ref ResourceRef) error {
				seen = append(seen, ref)
				return nil
			}
			d := &Deployment{
				Metadata: ObjectMeta{Namespace: "team-b", Name: "prod"},
				Spec: DeploymentSpec{
					TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
					RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
					ModelRef:   &tt.modelRef,
				},
			}

			require.NoError(t, d.ResolveRefs(context.Background(), resolver))
			require.Len(t, seen, 3)
			require.Equal(t, ResourceRef{
				Kind:      KindModel,
				Namespace: tt.wantNamespace,
				Name:      "claude-opus-4-8",
				Tag:       tt.wantTag,
			}, seen[2])
		})
	}
}

func TestDeploymentResolveRefs_UsesDefaultHarnessModel(t *testing.T) {
	var seen []ResourceRef
	resolver := func(_ context.Context, ref ResourceRef) error {
		seen = append(seen, ref)
		return nil
	}
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "team-b", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			Harness:    &DeploymentHarness{Type: "claude-code"},
		},
	}

	require.NoError(t, d.ResolveRefs(context.Background(), resolver))
	require.Len(t, seen, 3)
	require.Equal(t, ResourceRef{
		Kind:      KindModel,
		Namespace: "team-b",
		Name:      DefaultModelName,
	}, seen[2])
}

func TestDeploymentResolveRefs_ReportsDanglingModelRef(t *testing.T) {
	resolver := func(_ context.Context, ref ResourceRef) error {
		if ref.Kind == KindModel {
			return ErrDanglingRef
		}
		return nil
	}
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			ModelRef:   &ModelRef{Name: "missing"},
		},
	}

	err := d.ResolveRefs(context.Background(), resolver)
	require.Error(t, err)
	require.Contains(t, err.Error(), "spec.modelRef")
}

func TestDeploymentResolveRefs_ReportsDanglingDefaultHarnessModel(t *testing.T) {
	resolver := func(_ context.Context, ref ResourceRef) error {
		if ref.Kind == KindModel && ref.Name == DefaultModelName {
			return ErrDanglingRef
		}
		return nil
	}
	d := &Deployment{
		Metadata: ObjectMeta{Namespace: "default", Name: "prod"},
		Spec: DeploymentSpec{
			TargetRef:  ResourceRef{Kind: KindAgent, Name: "alice", Tag: "stable"},
			RuntimeRef: ResourceRef{Kind: KindRuntime, Name: "test-runtime"},
			Harness:    &DeploymentHarness{Type: "claude-code"},
		},
	}

	err := d.ResolveRefs(context.Background(), resolver)
	require.Error(t, err)
	require.Contains(t, err.Error(), "spec.modelRef")
}

// -----------------------------------------------------------------------------
// Runtime
// -----------------------------------------------------------------------------

func TestRuntimeValidate_RegisteredType(t *testing.T) {
	r := &Runtime{
		Metadata: ObjectMeta{Namespace: "default", Name: "test-runtime"},
		Spec:     RuntimeSpec{Type: testRuntimeType},
	}
	require.NoError(t, r.Validate())
}

func TestRuntimeValidate_RejectsUnknownType(t *testing.T) {
	r := &Runtime{
		Metadata: ObjectMeta{Namespace: "default", Name: "custom"},
		Spec:     RuntimeSpec{Type: "heroku"},
	}
	err := r.Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "heroku")
}

// TestRuntimeValidate_CanonicalizesType ensures Validate rewrites
// Spec.Type to its canonical CamelCase form regardless of input casing.
// Downstream adapter dispatch relies on exact-match equality, so the
// case-insensitive normalization MUST land at admission.
func TestRuntimeValidate_CanonicalizesType(t *testing.T) {
	for _, input := range []string{"testruntime", "TESTRUNTIME", "TestRuntime", " TestRuntime "} {
		r := &Runtime{
			Metadata: ObjectMeta{Namespace: "default", Name: "x"},
			Spec:     RuntimeSpec{Type: input},
		}
		require.NoError(t, r.Validate(), "input %q should validate", input)
		require.Equal(t, testRuntimeType, r.Spec.Type,
			"input %q should canonicalize to %q, got %q", input, testRuntimeType, r.Spec.Type)
	}
}

// -----------------------------------------------------------------------------
// MCPServer
// -----------------------------------------------------------------------------

func TestMCPServerValidate_OK(t *testing.T) {
	m := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
		Spec: MCPServerSpec{
			Title: "Tools",
			Source: &MCPServerSource{
				Package: &MCPPackage{
					Origin: MCPPackageOrigin{
						Type:       MCPPackageOriginTypeOCI,
						Identifier: "ghcr.io/example/mcp-tools:1.0.0",
						OCI:        &MCPPackageOriginOCI{ServerName: "io.example/mcp-tools"},
					},
					Transport: MCPTransport{Type: "stdio"},
				},
			},
		},
	}
	require.NoError(t, m.Validate())
}

func TestMCPServerValidate_RejectsBadRemote(t *testing.T) {
	r := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
		Spec: MCPServerSpec{
			Remote: &MCPRemote{Type: "streamable-http"}, // missing URL
		},
	}
	paths := failedFields(t, r.Validate())
	require.Contains(t, paths, "spec.remote.url")
}

func TestMCPServerValidate_RemoteAndSourceMutuallyExclusive(t *testing.T) {
	m := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
		Spec: MCPServerSpec{
			Source: &MCPServerSource{
				Package: &MCPPackage{
					Origin: MCPPackageOrigin{
						Type:       MCPPackageOriginTypeOCI,
						Identifier: "ghcr.io/example/mcp-tools:1.0.0",
						OCI:        &MCPPackageOriginOCI{ServerName: "io.example/mcp-tools"},
					},
					Transport: MCPTransport{Type: "stdio"},
				},
			},
			Remote: &MCPRemote{Type: "streamable-http", URL: "https://example.test/mcp"},
		},
	}
	paths := failedFields(t, m.Validate())
	require.Contains(t, paths, "spec")
}

func TestMCPServerValidate_RequiresSourceOrRemote(t *testing.T) {
	m := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
		Spec:     MCPServerSpec{},
	}
	paths := failedFields(t, m.Validate())
	require.Contains(t, paths, "spec")
}

func TestMCPServerValidate_IconURL(t *testing.T) {
	for _, tc := range iconURLCases {
		t.Run(tc.name, func(t *testing.T) {
			m := &MCPServer{
				Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
				Spec: MCPServerSpec{
					IconURL: tc.iconURL,
					Remote:  &MCPRemote{Type: "streamable-http", URL: "https://example.test/mcp"},
				},
			}
			err := m.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Contains(t, failedFields(t, err), "spec.iconUrl")
		})
	}
}

func TestMCPServerValidate_HTTPPortRange(t *testing.T) {
	mk := func(port uint16) *MCPServer {
		return &MCPServer{
			Metadata: ObjectMeta{Name: "x"},
			Spec: MCPServerSpec{
				Source: &MCPServerSource{
					Package: &MCPPackage{
						Origin: MCPPackageOrigin{
							Type:       MCPPackageOriginTypeOCI,
							Identifier: "ghcr.io/example/img:latest",
							OCI:        &MCPPackageOriginOCI{ServerName: "io.example/x"},
						},
						Transport: MCPTransport{Type: "http", Port: port},
					},
				},
			},
		}
	}
	const portPath = "spec.source.package.transport.port"
	require.Contains(t, failedFields(t, mk(0).Validate()), portPath, "http with port 0 must fail")
	require.NotContains(t, failedFields(t, mk(8080).Validate()), portPath, "http with a valid port must pass the port check")
}

// TestMCPServerValidate_TransportTypeClosedSet asserts the transport type is
// restricted to {stdio, http} so integrations cannot interpret unknown values
// inconsistently.
func TestMCPServerValidate_TransportTypeClosedSet(t *testing.T) {
	m := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "tools", Tag: "v1"},
		Spec: MCPServerSpec{
			Source: &MCPServerSource{
				Package: &MCPPackage{
					Origin: MCPPackageOrigin{
						Type:       MCPPackageOriginTypeOCI,
						Identifier: "ghcr.io/example/mcp-tools:1.0.0",
						OCI:        &MCPPackageOriginOCI{ServerName: "io.example/mcp-tools"},
					},
					Transport: MCPTransport{Type: "sse"}, // not in the closed set
				},
			},
		},
	}
	err := m.Validate()
	require.Error(t, err)
	require.Contains(t, failedFields(t, err), "spec.source.package.transport.type")
	require.Contains(t, err.Error(), "sse", "error message should name the rejected value")
	require.Contains(t, err.Error(), ErrInvalidRef.Error(), "error should wrap ErrInvalidRef")
}

func TestValidateNameField(t *testing.T) {
	maxLabelLen := strings.Repeat("a", 63) // single segment at max label length
	tooLongSegment := strings.Repeat("a", 64)
	// 253-char dotted subdomain at the upper bound (4 segments of 63 + 3 dots = 255 → 3 segments of 63 + 1 of 61 + 3 dots = 253)
	maxSubdomain := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61)
	tooLongSubdomain := maxSubdomain + "x"

	testCases := []struct {
		label     string
		name      string
		expectErr bool
	}{
		// positives
		{"single char", "a", false},
		{"lowercase only", "myserver", false},
		{"contains hyphen", "my-server", false},
		{"single dot-separated segment at label max", maxLabelLen, false},
		{"dotted (reverse-DNS)", "io.example", false},
		{"deeply dotted", "mcp.fetch.v1", false},
		{"hyphen plus dot", "my-server.io", false},
		{"max-length subdomain", maxSubdomain, false},

		// negatives
		{"empty", "", true},
		{"contains uppercase", "MyServer", true},
		{"contains underscore", "my_server", true},
		{"contains slash", "example/server", true},
		{"leading hyphen", "-server", true},
		{"trailing hyphen", "server-", true},
		{"leading dot", ".server", true},
		{"trailing dot", "server.", true},
		{"double dot", "foo..bar", true},
		{"segment longer than 63 chars", tooLongSegment, true},
		{"total longer than 253 chars", tooLongSubdomain, true},
		{"single hyphen", "-", true},
		{"non-ascii", "café", true},
		{"contains space", "my server", true},
	}
	for _, c := range testCases {
		t.Run(c.label, func(t *testing.T) {
			err := validateNameField(c.name)
			if c.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateNameField_ErrorMessage(t *testing.T) {
	// Format errors should mention DNS-1123 so operators can self-diagnose.
	err := validateNameField("io.example/foo")
	require.Error(t, err)
	require.ErrorIs(t, err, ErrInvalidFormat)
	assert.Contains(t, err.Error(), "DNS-1123 subdomain")

	// Required-field errors should be the standard sentinel.
	err = validateNameField("")
	require.Error(t, err)
	require.ErrorIs(t, err, ErrRequiredField)
}

func TestValidateMCPPackageName(t *testing.T) {
	maxLenStr := strings.Repeat("a", 100) + "/" + strings.Repeat("b", 99)   // 200 chars, exact max
	longLenStr := strings.Repeat("a", 100) + "/" + strings.Repeat("b", 101) // 202 chars

	testCases := []struct {
		label     string
		name      string
		expectErr bool
	}{
		{"empty (caught by required check elsewhere)", "", false},
		{"single segment", "my-mcp", false},
		{"dotted single segment", "io.example.mcp", false},
		{"underscore in single segment", "my_mcp", false},
		{"multi-period dns name", "io.github.user/server", false},
		{"follows dns naming scheme", "com.example/foo", false},
		{"contains multiple special ascii chars", "foo.bar-baz/my_server", false},
		{"multiple slashes", "a/b/c", false},
		{"within max len", maxLenStr, false},
		{"single char", "a", false},
		{"too long", longLenStr, true},
		{"non-ascii", "café/foo", true},
		{"contains space", "io.example/my server", true},
		{"contains colon", "io.example:foo", true},
		{"contains exclamation", "foo!bar", true},
	}
	for _, c := range testCases {
		t.Run(c.label, func(t *testing.T) {
			err := validateMCPPackageName(c.name)
			if c.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMCPServerValidate_MCPPackageName_RejectsBadFormat(t *testing.T) {
	m := &MCPServer{
		TypeMeta: TypeMeta{APIVersion: "ar.dev/v1alpha1", Kind: KindMCPServer},
		Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
		Spec: MCPServerSpec{
			Source: &MCPServerSource{
				Package: &MCPPackage{
					Origin: MCPPackageOrigin{
						Type:       MCPPackageOriginTypeNPM,
						Identifier: "my-pkg",
						NPM: &MCPPackageOriginNPM{
							Version:    "1.0.0",
							ServerName: "has space", // invalid: spaces not allowed
						},
					},
					Transport: MCPTransport{Type: "stdio"},
				},
			},
		},
	}
	err := m.Validate()
	require.Error(t, err)
	paths := failedFields(t, err)
	require.Contains(t, paths, "spec.source.package.origin.npm.serverName")
}

func TestMCPServerValidate_MCPPackageName_AcceptsValid(t *testing.T) {
	m := &MCPServer{
		TypeMeta: TypeMeta{APIVersion: "ar.dev/v1alpha1", Kind: KindMCPServer},
		Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
		Spec: MCPServerSpec{
			Source: &MCPServerSource{
				Package: &MCPPackage{
					Origin: MCPPackageOrigin{
						Type:       MCPPackageOriginTypePyPI,
						Identifier: "mcp-server-fetch",
						PyPI: &MCPPackageOriginPyPI{
							Version:    "1.0.0",
							ServerName: "io.github.modelcontextprotocol/server-fetch",
						},
					},
					Transport: MCPTransport{Type: "stdio"},
				},
			},
		},
	}
	require.NoError(t, m.Validate())
}

// TestMCPServerValidate_ServerName_RequiredPerType asserts the new
// invariant: ServerName lives on whichever per-type sub-struct is set
// (NPM/PyPI/OCI), and is always required there. The error path is now
// per-type (e.g. spec.source.package.origin.npm.serverName) rather than
// the old flat spec.source.package.serverName.
func TestMCPServerValidate_ServerName_RequiredPerType(t *testing.T) {
	cases := []struct {
		name   string
		pkg    *MCPPackage
		expect string
	}{
		{
			name: "npm",
			pkg: &MCPPackage{
				Origin: MCPPackageOrigin{
					Type:       MCPPackageOriginTypeNPM,
					Identifier: "my-pkg",
					NPM:        &MCPPackageOriginNPM{Version: "1.0.0"}, // ServerName missing
				},
				Transport: MCPTransport{Type: "stdio"},
			},
			expect: "spec.source.package.origin.npm.serverName",
		},
		{
			name: "pypi",
			pkg: &MCPPackage{
				Origin: MCPPackageOrigin{
					Type:       MCPPackageOriginTypePyPI,
					Identifier: "my-pkg",
					PyPI:       &MCPPackageOriginPyPI{Version: "1.0.0"}, // ServerName missing
				},
				Transport: MCPTransport{Type: "stdio"},
			},
			expect: "spec.source.package.origin.pypi.serverName",
		},
		{
			name: "oci",
			pkg: &MCPPackage{
				Origin: MCPPackageOrigin{
					Type:       MCPPackageOriginTypeOCI,
					Identifier: "ghcr.io/example/my-pkg:1.0.0",
					OCI:        &MCPPackageOriginOCI{}, // ServerName missing
				},
				Transport: MCPTransport{Type: "stdio"},
			},
			expect: "spec.source.package.origin.oci.serverName",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &MCPServer{
				TypeMeta: TypeMeta{APIVersion: "ar.dev/v1alpha1", Kind: KindMCPServer},
				Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
				Spec:     MCPServerSpec{Source: &MCPServerSource{Package: tc.pkg}},
			}
			err := m.Validate()
			require.Error(t, err)
			paths := failedFields(t, err)
			require.Contains(t, paths, tc.expect)
		})
	}
}

// TestMCPServerValidate_OriginPolymorphism covers the new discriminated-
// union invariant: exactly one of NPM/PyPI/OCI must be non-nil, and the
// sub-struct must match Origin.Type.
func TestMCPServerValidate_OriginPolymorphism(t *testing.T) {
	mk := func(o MCPPackageOrigin) *MCPServer {
		return &MCPServer{
			TypeMeta: TypeMeta{APIVersion: "ar.dev/v1alpha1", Kind: KindMCPServer},
			Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
			Spec: MCPServerSpec{Source: &MCPServerSource{Package: &MCPPackage{
				Origin:    o,
				Transport: MCPTransport{Type: "stdio"},
			}}},
		}
	}

	t.Run("zero sub-structs set is rejected", func(t *testing.T) {
		paths := failedFields(t, mk(MCPPackageOrigin{
			Type:       MCPPackageOriginTypeNPM,
			Identifier: "my-pkg",
		}).Validate())
		require.Contains(t, paths, "spec.source.package.origin")
	})

	t.Run("multiple sub-structs set is rejected", func(t *testing.T) {
		paths := failedFields(t, mk(MCPPackageOrigin{
			Type:       MCPPackageOriginTypeNPM,
			Identifier: "my-pkg",
			NPM:        &MCPPackageOriginNPM{Version: "1.0.0", ServerName: "io.example/x"},
			PyPI:       &MCPPackageOriginPyPI{Version: "1.0.0", ServerName: "io.example/x"},
		}).Validate())
		require.Contains(t, paths, "spec.source.package.origin")
	})

	t.Run("type mismatched with sub-struct is rejected", func(t *testing.T) {
		// Type=npm but only PyPI sub-struct is set.
		paths := failedFields(t, mk(MCPPackageOrigin{
			Type:       MCPPackageOriginTypeNPM,
			Identifier: "my-pkg",
			PyPI:       &MCPPackageOriginPyPI{Version: "1.0.0", ServerName: "io.example/x"},
		}).Validate())
		require.Contains(t, paths, "spec.source.package.origin.npm")
	})

	t.Run("unsupported type is rejected", func(t *testing.T) {
		paths := failedFields(t, mk(MCPPackageOrigin{
			Type:       "bogus",
			Identifier: "my-pkg",
			NPM:        &MCPPackageOriginNPM{Version: "1.0.0", ServerName: "io.example/x"},
		}).Validate())
		require.Contains(t, paths, "spec.source.package.origin.type")
	})
}

// TestMCPServerValidate_OriginTypeRequired asserts the field-path
// rename from `registryType` to `origin.type` (required when Source.Package
// is set).
func TestMCPServerValidate_OriginTypeRequired(t *testing.T) {
	m := &MCPServer{
		TypeMeta: TypeMeta{APIVersion: "ar.dev/v1alpha1", Kind: KindMCPServer},
		Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
		Spec: MCPServerSpec{Source: &MCPServerSource{Package: &MCPPackage{
			Origin: MCPPackageOrigin{
				// Type intentionally omitted; Identifier present
				Identifier: "my-pkg",
				NPM:        &MCPPackageOriginNPM{Version: "1.0.0", ServerName: "io.example/x"},
			},
			Transport: MCPTransport{Type: "stdio"},
		}}},
	}
	paths := failedFields(t, m.Validate())
	require.Contains(t, paths, "spec.source.package.origin.type")
}

func TestMCPServerValidateRegistries_UsesPerTypeServerName(t *testing.T) {
	var gotClaim string
	validator := func(_ context.Context, _ MCPPackageOrigin, claim string) error {
		gotClaim = claim
		return nil
	}
	m := &MCPServer{
		Metadata: ObjectMeta{Namespace: "default", Name: "my-server"},
		Spec: MCPServerSpec{Source: &MCPServerSource{Package: &MCPPackage{
			Origin: MCPPackageOrigin{
				Type:       MCPPackageOriginTypePyPI,
				Identifier: "mcp-server-fetch",
				PyPI: &MCPPackageOriginPyPI{
					Version:    "1.0.0",
					ServerName: "io.github.modelcontextprotocol/server-fetch",
				},
			},
			Transport: MCPTransport{Type: "stdio"},
		}}},
	}
	require.NoError(t, m.ValidateRegistries(context.Background(), validator))
	require.Equal(t, "io.github.modelcontextprotocol/server-fetch", gotClaim)
}

// -----------------------------------------------------------------------------
// Skill
// -----------------------------------------------------------------------------

func TestSkillValidate_IconURL(t *testing.T) {
	for _, tc := range iconURLCases {
		t.Run(tc.name, func(t *testing.T) {
			s := &Skill{
				Metadata: ObjectMeta{Namespace: "default", Name: "my-skill", Tag: "v1"},
				Spec:     SkillSpec{IconURL: tc.iconURL},
			}
			err := s.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Contains(t, failedFields(t, err), "spec.iconUrl")
		})
	}
}

// -----------------------------------------------------------------------------
// Prompt
// -----------------------------------------------------------------------------

func TestPromptValidate_IconURL(t *testing.T) {
	for _, tc := range iconURLCases {
		t.Run(tc.name, func(t *testing.T) {
			p := &Prompt{
				Metadata: ObjectMeta{Namespace: "default", Name: "my-prompt", Tag: "v1"},
				Spec:     PromptSpec{Content: "hello", IconURL: tc.iconURL},
			}
			err := p.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Contains(t, failedFields(t, err), "spec.iconUrl")
		})
	}
}
