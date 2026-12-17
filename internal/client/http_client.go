package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ProblemError struct {
	Type      string            `json:"type"`
	Title     string            `json:"title"`
	Status    int               `json:"status"`
	Detail    string            `json:"detail"`
	Instance  string            `json:"instance"`
	RequestID string            `json:"request_id"`
	Errors    map[string]string `json:"errors"`
}

func (e *ProblemError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("API error %d (%s): %s", e.Status, e.Title, e.Detail)
	}
	if e.Title != "" {
		return fmt.Sprintf("API error %d (%s)", e.Status, e.Title)
	}
	return fmt.Sprintf("API error %d", e.Status)
}

type AuthMeResponse struct {
	User struct {
		ID             string `json:"id"`
		OrganizationID string `json:"organization_id"`
		Email          string `json:"email"`
		FullName       string `json:"full_name"`
	} `json:"user"`
	Actor struct {
		UserID         string   `json:"user_id"`
		OrganizationID string   `json:"organization_id"`
		Email          string   `json:"email"`
		IsSuperAdmin   bool     `json:"is_super_admin"`
		TeamIDs        []string `json:"team_ids"`
		AuthMethod     string   `json:"auth_method"`
	} `json:"actor"`
}

type ProjectSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type EnvironmentSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type ServiceSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type ResourceSummary struct {
	ID            string `json:"id"`
	EnvironmentID string `json:"environment_id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	ResourceType  string `json:"resource_type"`
}

type ServiceContextView struct {
	Service struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"service"`
	OwnerTeam struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
	} `json:"owner_team"`
	Environment struct {
		ID           string `json:"id"`
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		IsProduction bool   `json:"is_production"`
	} `json:"environment"`
	BoundResources []struct {
		ID           string `json:"id"`
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		ResourceType string `json:"resource_type"`
		AccessMode   string `json:"access_mode"`
	} `json:"bound_resources"`
	CallerEffectiveRole string `json:"caller_effective_role"`
	ActiveConfigVersion int    `json:"active_config_version"`
	SecretRefCount      int    `json:"secret_ref_count"`
	PendingChangesCount int    `json:"pending_changes_count"`
}

type VersionVector struct {
	ConfigVersion    int            `json:"config_version"`
	ResourceVersions map[string]int `json:"resource_versions"`
	SecretVersions   map[string]int `json:"secret_versions"`
}

type RuntimeBundle struct {
	ServiceID       string                    `json:"service_id"`
	EnvironmentID   string                    `json:"environment_id"`
	ProjectSlug     string                    `json:"project_slug"`
	ServiceSlug     string                    `json:"service_slug"`
	EnvironmentSlug string                    `json:"environment_slug"`
	ETag            string                    `json:"etag"`
	VersionVector   VersionVector             `json:"version_vector"`
	Configs         map[string]string         `json:"configs"`
	Resources       map[string]map[string]any `json:"resources"`
	Secrets         map[string]string         `json:"secrets"`
	FlatEnv         map[string]string         `json:"flat_env"`
	GeneratedAt     time.Time                 `json:"generated_at"`
}

type ConfigEntry struct {
	Key       string `json:"config_key"`
	ValueType string `json:"value_type"`
	Value     string `json:"config_value"`
}

type EnvComparisonValueDiff struct {
	Key             string `json:"config_key"`
	SourceValueType string `json:"source_value_type"`
	TargetValueType string `json:"target_value_type"`
	SourceValue     string `json:"source_value"`
	TargetValue     string `json:"target_value"`
}

type EnvironmentComparisonResult struct {
	SourceEnvSlug   string                   `json:"source_env_slug"`
	TargetEnvSlug   string                   `json:"target_env_slug"`
	MissingInTarget []ConfigEntry            `json:"missing_in_target"`
	MissingInSource []ConfigEntry            `json:"missing_in_source"`
	ValueDiffs      []EnvComparisonValueDiff `json:"value_diffs"`
	MatchingKeys    []string                 `json:"matching_keys"`
}

type DriftReason struct {
	Dimension string `json:"dimension"`
	Key       string `json:"key"`
	Expected  int    `json:"expected"`
	Actual    int    `json:"actual"`
}

type HeartbeatPayload struct {
	Project                string         `json:"project"`
	Service                string         `json:"service"`
	Environment            string         `json:"environment"`
	InstanceID             string         `json:"instance_id"`
	Hostname               string         `json:"hostname"`
	ClientType             string         `json:"client_type"`
	ClientVersion          string         `json:"client_version"`
	DeploymentVersion      string         `json:"deployment_version,omitempty"`
	ActiveConfigVersion    int            `json:"active_config_version"`
	ActiveResourceVersions map[string]int `json:"active_resource_versions"`
	ActiveSecretVersions   map[string]int `json:"active_secret_versions"`
	BundleChecksum         string         `json:"bundle_checksum"`
}

type HeartbeatResponse struct {
	InstanceID     string        `json:"instance_id"`
	DriftStatus    string        `json:"drift_status"`
	DriftReasons   []DriftReason `json:"drift_reasons"`
	LatestETag     string        `json:"latest_etag"`
	ReloadRequired bool          `json:"reload_required"`
}

type DeregisterPayload struct {
	Project     string `json:"project"`
	Service     string `json:"service"`
	Environment string `json:"environment"`
	InstanceID  string `json:"instance_id"`
}

type RequestAccessCmd struct {
	EnvironmentID   string `json:"environment_id"`
	ScopeType       string `json:"scope_type"`
	ScopeID         string `json:"scope_id"`
	RequestedRole   string `json:"requested_role"`
	DurationMinutes int    `json:"duration_minutes"`
	Reason          string `json:"reason"`
}

type AccessRequest struct {
	ID              string     `json:"id"`
	ProjectID       string     `json:"project_id"`
	EnvironmentID   string     `json:"environment_id"`
	ScopeType       string     `json:"scope_type"`
	ScopeID         string     `json:"scope_id"`
	RequestedRole   string     `json:"requested_role"`
	DurationMinutes int        `json:"duration_minutes"`
	Status          string     `json:"status"`
	Reason          string     `json:"reason"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type EphemeralCredentials struct {
	LeaseID           string    `json:"lease_id"`
	SecretLeaseID     string    `json:"secret_lease_id"`
	Username          string    `json:"username"`
	Password          string    `json:"password"`
	Host              string    `json:"host"`
	Port              int       `json:"port"`
	DatabaseName      string    `json:"database_name"`
	TTLSeconds        int       `json:"ttl_seconds"`
	ExpiresAt         time.Time `json:"expires_at"`
	ConnectionCommand string    `json:"connection_command"`
}

type envelope[T any] struct {
	Data T `json:"data"`
}

type HTTPClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func NewHTTPClient(baseURL, token string, timeout time.Duration) *HTTPClient {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &HTTPClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token:   strings.TrimSpace(token),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HTTPClient) WhoAmI(ctx context.Context) (*AuthMeResponse, error) {
	var resp envelope[AuthMeResponse]
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/auth/me", nil, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) ListProjects(ctx context.Context) ([]ProjectSummary, error) {
	var resp envelope[[]ProjectSummary]
	if err := c.doJSON(ctx, http.MethodGet, "/api/v1/projects", nil, "", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (c *HTTPClient) ResolveProjectID(ctx context.Context, projectRef string) (string, error) {
	projects, err := c.ListProjects(ctx)
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(projectRef)
	for _, p := range projects {
		if p.ID == trimmed || p.Slug == trimmed {
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("project %q not found", projectRef)
}

func (c *HTTPClient) ListEnvironments(ctx context.Context, projectID string) ([]EnvironmentSummary, error) {
	var resp envelope[[]EnvironmentSummary]
	path := fmt.Sprintf("/api/v1/projects/%s/environments", url.PathEscape(projectID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, "", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (c *HTTPClient) ResolveEnvironmentID(ctx context.Context, projectID, envRef string) (string, error) {
	envs, err := c.ListEnvironments(ctx, projectID)
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(envRef)
	for _, e := range envs {
		if e.ID == trimmed || e.Slug == trimmed {
			return e.ID, nil
		}
	}
	return "", fmt.Errorf("environment %q not found in project %s", envRef, projectID)
}

func (c *HTTPClient) ListServices(ctx context.Context, projectID string) ([]ServiceSummary, error) {
	var resp envelope[[]ServiceSummary]
	path := fmt.Sprintf("/api/v1/projects/%s/services", url.PathEscape(projectID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, "", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (c *HTTPClient) ResolveServiceID(ctx context.Context, projectID, serviceRef string) (string, error) {
	services, err := c.ListServices(ctx, projectID)
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(serviceRef)
	for _, s := range services {
		if s.ID == trimmed || s.Slug == trimmed {
			return s.ID, nil
		}
	}
	return "", fmt.Errorf("service %q not found in project %s", serviceRef, projectID)
}

func (c *HTTPClient) ListResources(ctx context.Context, projectID string) ([]ResourceSummary, error) {
	var resp envelope[[]ResourceSummary]
	path := fmt.Sprintf("/api/v1/projects/%s/resources", url.PathEscape(projectID))
	if err := c.doJSON(ctx, http.MethodGet, path, nil, "", &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

func (c *HTTPClient) ResolveResourceID(ctx context.Context, projectID, envID, resourceRef string) (string, error) {
	resources, err := c.ListResources(ctx, projectID)
	if err != nil {
		return "", err
	}
	trimmed := strings.TrimSpace(resourceRef)
	for _, r := range resources {
		if r.ID == trimmed {
			return r.ID, nil
		}
		if r.Slug == trimmed && (envID == "" || r.EnvironmentID == envID) {
			return r.ID, nil
		}
	}
	return "", fmt.Errorf("resource %q not found in project %s", resourceRef, projectID)
}

func (c *HTTPClient) GetServiceContext(ctx context.Context, projectID, serviceSlug, envSlug string) (*ServiceContextView, error) {
	q := url.Values{}
	q.Set("env", envSlug)
	path := fmt.Sprintf("/api/v1/projects/%s/services/%s/context?%s",
		url.PathEscape(projectID),
		url.PathEscape(serviceSlug),
		q.Encode(),
	)
	var resp envelope[ServiceContextView]
	if err := c.doJSON(ctx, http.MethodGet, path, nil, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) FetchRuntimeBundle(
	ctx context.Context,
	projectSlug, serviceSlug, envSlug string,
	resolveSecrets bool,
	ifNoneMatch string,
) (*RuntimeBundle, bool, error) {
	q := url.Values{}
	q.Set("project", projectSlug)
	q.Set("service", serviceSlug)
	q.Set("env", envSlug)
	if resolveSecrets {
		q.Set("resolve_secrets", "true")
	}

	path := "/api/v1/runtime/bundle?" + q.Encode()
	req, err := c.newRequest(ctx, http.MethodGet, path, nil, ifNoneMatch)
	if err != nil {
		return nil, false, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotModified {
		return nil, true, nil
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, false, parseProblemError(res)
	}

	var resp envelope[RuntimeBundle]
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		return nil, false, fmt.Errorf("decode runtime bundle: %w", err)
	}
	return &resp.Data, false, nil
}

func (c *HTTPClient) CompareEnvironments(
	ctx context.Context,
	projectID, serviceID, baseEnvID, compareEnvID string,
) (*EnvironmentComparisonResult, error) {
	q := url.Values{}
	q.Set("service_id", serviceID)
	q.Set("base_env_id", baseEnvID)
	q.Set("compare_env_id", compareEnvID)

	path := fmt.Sprintf("/api/v1/projects/%s/configs/compare?%s", url.PathEscape(projectID), q.Encode())
	var resp envelope[EnvironmentComparisonResult]
	if err := c.doJSON(ctx, http.MethodGet, path, nil, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) SendHeartbeat(ctx context.Context, payload HeartbeatPayload) (*HeartbeatResponse, error) {
	var resp envelope[HeartbeatResponse]
	if err := c.doJSON(ctx, http.MethodPost, "/api/v1/telemetry/heartbeat", payload, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) DeregisterInstance(ctx context.Context, payload DeregisterPayload) error {
	return c.doJSON(ctx, http.MethodPost, "/api/v1/telemetry/deregister", payload, "", nil)
}

func (c *HTTPClient) RequestAccess(ctx context.Context, projectID string, cmd RequestAccessCmd) (*AccessRequest, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/access-requests", url.PathEscape(projectID))
	var resp envelope[AccessRequest]
	if err := c.doJSON(ctx, http.MethodPost, path, cmd, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) IssueCredentials(ctx context.Context, projectID, reqID string) (*EphemeralCredentials, error) {
	path := fmt.Sprintf("/api/v1/projects/%s/access-requests/%s/credentials",
		url.PathEscape(projectID),
		url.PathEscape(reqID),
	)
	var resp envelope[EphemeralCredentials]
	if err := c.doJSON(ctx, http.MethodPost, path, map[string]any{}, "", &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *HTTPClient) newRequest(
	ctx context.Context,
	method, path string,
	body any,
	ifNoneMatch string,
) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if strings.TrimSpace(ifNoneMatch) != "" {
		trimmed := strings.TrimSpace(ifNoneMatch)
		if !strings.HasPrefix(trimmed, "\"") {
			trimmed = "\"" + trimmed + "\""
		}
		req.Header.Set("If-None-Match", trimmed)
	}

	return req, nil
}

func (c *HTTPClient) doJSON(
	ctx context.Context,
	method, path string,
	body any,
	ifNoneMatch string,
	out any,
) error {
	req, err := c.newRequest(ctx, method, path, body, ifNoneMatch)
	if err != nil {
		return err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return parseProblemError(res)
	}

	if out == nil || res.StatusCode == http.StatusNoContent {
		return nil
	}

	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func parseProblemError(res *http.Response) error {
	raw, err := io.ReadAll(res.Body)
	if err != nil || len(raw) == 0 {
		return &ProblemError{
			Status: res.StatusCode,
			Title:  http.StatusText(res.StatusCode),
		}
	}

	var problem ProblemError
	if jsonErr := json.Unmarshal(raw, &problem); jsonErr == nil && (problem.Title != "" || problem.Detail != "") {
		if problem.Status == 0 {
			problem.Status = res.StatusCode
		}
		return &problem
	}

	return &ProblemError{
		Status: res.StatusCode,
		Title:  http.StatusText(res.StatusCode),
		Detail: strings.TrimSpace(string(raw)),
	}
}
