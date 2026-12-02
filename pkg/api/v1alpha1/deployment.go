package v1alpha1

// Deployment is the typed envelope for kind=Deployment resources.
//
// Deployment's metadata.name is independent from the thing it deploys
// (Spec.TemplateRef), so multiple Deployments can target the same Agent or
// MCPServer with different user-chosen names, runtimes, and configs. Identity
// is namespace/name; the deployed content is pinned separately through
// spec.targetRef.tag.
type Deployment struct {
	TypeMeta `json:",inline" yaml:",inline"`
	Metadata ObjectMeta       `json:"metadata" yaml:"metadata"`
	Spec     DeploymentSpec   `json:"spec" yaml:"spec"`
	Status   DeploymentStatus `json:"status,omitzero" yaml:"status,omitempty"`
}

// DeploymentStatus is the public observed state of a Deployment.
type DeploymentStatus struct {
	Status  `json:",inline" yaml:",inline"`
	Runtime *DeploymentRuntimeStatus `json:"runtime,omitempty" yaml:"runtime,omitempty"`
}

// DeploymentRuntimeStatus identifies the provider runtime serving a Deployment.
type DeploymentRuntimeStatus struct {
	ID         string `json:"id,omitempty" yaml:"id,omitempty"`
	Name       string `json:"name,omitempty" yaml:"name,omitempty"`
	ResourceID string `json:"resourceId,omitempty" yaml:"resourceId,omitempty"`
	// Endpoint is the primary URL of the deployed workload.
	Endpoint string `json:"endpoint,omitempty" yaml:"endpoint,omitempty"`
	// Endpoints lists the URL of each protocol served by a deployed Agent,
	// for runtimes able to report them. Endpoint is kept for existing
	// clients and holds the primary protocol's URL.
	Endpoints []DeploymentEndpoint `json:"endpoints,omitempty" yaml:"endpoints,omitempty"`
}

// DeploymentEndpoint is the reachable URL of one protocol served by a
// deployed workload.
type DeploymentEndpoint struct {
	Protocol AgentProtocol `json:"protocol" yaml:"protocol" enum:"A2A,HTTP,OpenAIResponses,AGUI"`
	URL      string        `json:"url" yaml:"url"`
}

func init() {
	MustRegisterKind[*Deployment, DeploymentSpec](
		KindDeployment,
		WithMutableObjectStorage(),
	)
}

// Deployment origin annotations distinguish registry-managed Deployment rows
// from provider-discovered rows materialized into the same table.
const (
	DeploymentOriginAnnotation                = "agentregistry.solo.io/origin"
	DeploymentDiscoveredRuntimeAnnotation     = "agentregistry.solo.io/discovered-runtime"
	DeploymentDiscoveredRuntimeTypeAnnotation = "agentregistry.solo.io/discovered-runtime-type"
	DeploymentOriginManaged                   = "managed"
	DeploymentOriginDiscovered                = "discovered"
)

// IsDiscoveredDeployment reports whether a Deployment row was materialized from
// provider discovery rather than authored as registry-managed desired state.
func IsDiscoveredDeployment(deployment *Deployment) bool {
	if deployment == nil || deployment.Metadata.Annotations == nil {
		return false
	}
	return deployment.Metadata.Annotations[DeploymentOriginAnnotation] == DeploymentOriginDiscovered
}

// DeploymentDesiredState lifecycle intents. Empty is equivalent to
// DesiredStateDeployed.
const (
	DesiredStateDeployed   = "deployed"
	DesiredStateUndeployed = "undeployed"
)

// DeploymentSpec is the deployment resource's declarative body.
//
// TargetRef is required and must name a top-level Agent or MCPServer. The
// referenced resource's spec is the source of truth for what to run; this
// Deployment contributes only runtime overrides (env, runtimeConfig) and
// lifecycle intent (desiredState).
//
// RuntimeRef is required and must name a top-level Runtime. The embedding
// application registers the adapters that resolve how and where the target is
// executed.
type DeploymentSpec struct {
	TargetRef  ResourceRef `json:"targetRef" yaml:"targetRef"`
	RuntimeRef ResourceRef `json:"runtimeRef" yaml:"runtimeRef"`
	// ModelRef selects the tagged Model for this Deployment. When omitted from
	// a harness Agent Deployment, it defaults to Model/default@latest in the
	// Deployment namespace. It remains optional with no implicit selection for
	// non-harness Agent and MCPServer Deployments. Provider, endpoint, and auth
	// configuration remain on the referenced Model.
	ModelRef     *ModelRef `json:"modelRef,omitempty" yaml:"modelRef,omitempty"`
	DesiredState string    `json:"desiredState,omitempty" yaml:"desiredState,omitempty"`
	// DeploymentRefs declaratively binds this Deployment to other
	// Deployments — e.g. an Agent Deployment binding to the MCPServer
	// Deployments whose status should feed its runtime config. Stored
	// and structurally validated; binding semantics are owned by the
	// kind's reconciler.
	DeploymentRefs []DeploymentRef   `json:"deploymentRefs,omitempty" yaml:"deploymentRefs,omitempty"`
	Env            map[string]string `json:"env,omitempty" yaml:"env,omitempty"`
	// RuntimeConfig carries adapter-specific per-Deployment configuration.
	// Its schema is selected by the resolved Runtime type and validated by that
	// runtime's DeploymentAdapter.
	RuntimeConfig map[string]any `json:"runtimeConfig,omitempty" yaml:"runtimeConfig,omitempty"`
	// Harness selects a compatible harness for Agent deployments and configures
	// rollout-specific harness policy. Omitted for BYO image/source Agent
	// deployments and MCPServer deployments.
	Harness *DeploymentHarness `json:"harness,omitempty" yaml:"harness,omitempty"`
}

// EffectiveModelRef returns the explicit ModelRef or the conventional
// namespace-scoped default for a harness Agent Deployment. It returns nil for
// non-harness Agent and MCPServer Deployments that omit ModelRef.
func (s *DeploymentSpec) EffectiveModelRef() *ModelRef {
	if s == nil {
		return nil
	}
	if s.ModelRef != nil {
		return s.ModelRef
	}
	if s.TargetRef.Kind == KindAgent && s.Harness != nil {
		return &ModelRef{Name: DefaultModelName}
	}
	return nil
}

// DeploymentHarness selects the concrete harness to run for one Deployment.
// The target Agent declares compatibility; the Runtime supplies concrete
// runner support such as container images.
type DeploymentHarness struct {
	// Type is the selected harness family, e.g. "claude-code", "codex".
	Type string `json:"type" yaml:"type"`

	// PermissionMode controls the harness tool-permission posture, e.g.
	// "default", "acceptEdits", "bypassPermissions". Empty defaults to
	// "bypassPermissions" for headless harness runtimes (no interactive
	// approval is possible); subject to security review.
	PermissionMode string `json:"permissionMode,omitempty" yaml:"permissionMode,omitempty"`
}
