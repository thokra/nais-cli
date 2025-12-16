//go:build mock

package client

import (
	"context"
	"strings"
	"testing"

	"github.com/nais/cli/internal/naisapi/gql"
)

func TestMockClient_GetCurrentUser(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	user, err := client.GetCurrentUser(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user.Email != "mock-user@example.com" {
		t.Errorf("expected email mock-user@example.com, got %s", user.Email)
	}

	if user.IsAdmin {
		t.Error("expected non-admin user")
	}
}

func TestMockClient_GetUserTeams(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	teams, err := client.GetUserTeams(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(teams) != 2 {
		t.Errorf("expected 2 teams, got %d", len(teams))
	}

	// Check first team
	if teams[0].Team.Slug != "team-alpha" {
		t.Errorf("expected team-alpha, got %s", teams[0].Team.Slug)
	}
}

func TestMockClient_ListTeams(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	resp, err := client.ListTeams(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Teams.Nodes) != 3 {
		t.Errorf("expected 3 teams, got %d", len(resp.Teams.Nodes))
	}
}

func TestMockClient_GetTeam(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	resp, err := client.GetTeam(context.Background(), "team-alpha")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	if resp.Team.Slug != "team-alpha" {
		t.Errorf("expected team-alpha, got %s", resp.Team.Slug)
	}

	if resp.Team.SlackChannel != "#team-alpha" {
		t.Errorf("expected #team-alpha, got %s", resp.Team.SlackChannel)
	}
}

func TestMockClient_GetTeam_NotFound(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	resp, err := client.GetTeam(context.Background(), "nonexistent-team")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp != nil {
		t.Error("expected nil for nonexistent team")
	}
}

func TestMockClient_GetTeamMembers(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	members, err := client.GetTeamMembers(context.Background(), "team-alpha")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(members) != 2 {
		t.Errorf("expected 2 members, got %d", len(members))
	}

	// Check owner
	if members[0].Role != gql.TeamMemberRoleOwner {
		t.Errorf("expected owner role, got %s", members[0].Role)
	}
	if members[0].User.Name != "Alice Owner" {
		t.Errorf("expected Alice Owner, got %s", members[0].User.Name)
	}
}

func TestMockClient_GetTeamMembersPaginated(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	// Test first page
	resp, err := client.GetTeamMembersPaginated(context.Background(), "team-alpha", 2, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Members.Nodes) != 2 {
		t.Errorf("expected 2 members on first page, got %d", len(resp.Team.Members.Nodes))
	}

	if resp.Team.Members.PageInfo.TotalCount != 4 {
		t.Errorf("expected total count 4, got %d", resp.Team.Members.PageInfo.TotalCount)
	}

	if !resp.Team.Members.PageInfo.HasNextPage {
		t.Error("expected has_next_page to be true")
	}

	// Check first member is owner
	if resp.Team.Members.Nodes[0].Role != gql.TeamMemberRoleOwner {
		t.Errorf("expected owner role, got %s", resp.Team.Members.Nodes[0].Role)
	}

	// Test second page using cursor
	cursor := resp.Team.Members.PageInfo.EndCursor
	resp, err = client.GetTeamMembersPaginated(context.Background(), "team-alpha", 2, cursor)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Members.Nodes) != 2 {
		t.Errorf("expected 2 members on second page, got %d", len(resp.Team.Members.Nodes))
	}

	if resp.Team.Members.PageInfo.HasNextPage {
		t.Error("expected has_next_page to be false on last page")
	}
}

func TestMockClient_GetTeamMembersPaginated_AllAtOnce(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	// Request all members at once
	resp, err := client.GetTeamMembersPaginated(context.Background(), "team-alpha", 100, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Members.Nodes) != 4 {
		t.Errorf("expected 4 members, got %d", len(resp.Team.Members.Nodes))
	}

	if resp.Team.Members.PageInfo.HasNextPage {
		t.Error("expected has_next_page to be false when all members returned")
	}
}

func TestMockClient_ListApplications_HealthyScenario(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	apps := resp.Team.Applications.Nodes
	if len(apps) != 1 {
		t.Fatalf("expected 1 app, got %d", len(apps))
	}

	if apps[0].Name != "healthy-app" {
		t.Errorf("expected healthy-app, got %s", apps[0].Name)
	}

	if apps[0].State != gql.ApplicationStateRunning {
		t.Errorf("expected RUNNING state, got %s", apps[0].State)
	}

	// Check instances are running
	for _, inst := range apps[0].Instances.Nodes {
		if inst.Status.State != gql.ApplicationInstanceStateRunning {
			t.Errorf("expected running instance, got %s", inst.Status.State)
		}
	}
}

func TestMockClient_ListApplications_FailingScenario(t *testing.T) {
	client := NewMockClient(ScenarioFailingInstance)

	resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	apps := resp.Team.Applications.Nodes
	if len(apps) != 1 {
		t.Fatalf("expected 1 app, got %d", len(apps))
	}

	if apps[0].Name != "failing-app" {
		t.Errorf("expected failing-app, got %s", apps[0].Name)
	}

	if apps[0].State != gql.ApplicationStateNotRunning {
		t.Errorf("expected NOT_RUNNING state, got %s", apps[0].State)
	}
}

func TestMockClient_ListApplications_CrashLoopScenario(t *testing.T) {
	client := NewMockClient(ScenarioCrashLoop)

	resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	apps := resp.Team.Applications.Nodes
	if len(apps) != 1 {
		t.Fatalf("expected 1 app, got %d", len(apps))
	}

	if apps[0].Name != "crashloop-app" {
		t.Errorf("expected crashloop-app, got %s", apps[0].Name)
	}

	// All instances should be failing
	for _, inst := range apps[0].Instances.Nodes {
		if inst.Status.State != gql.ApplicationInstanceStateFailing {
			t.Errorf("expected failing instance, got %s", inst.Status.State)
		}
	}
}

func TestMockClient_ListApplications_WithFilter(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	// Filter by environment
	filter := gql.TeamApplicationsFilter{
		Environments: []string{"prod"},
	}

	resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Applications.Nodes) != 1 {
		t.Errorf("expected 1 app in prod, got %d", len(resp.Team.Applications.Nodes))
	}

	// Filter by non-existent environment
	filter = gql.TeamApplicationsFilter{
		Environments: []string{"nonexistent"},
	}

	resp, err = client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Applications.Nodes) != 0 {
		t.Errorf("expected 0 apps in nonexistent env, got %d", len(resp.Team.Applications.Nodes))
	}
}

func TestMockClient_ListApplications_WithNameFilter(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	filter := gql.TeamApplicationsFilter{
		Name: "healthy-app",
	}

	resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Applications.Nodes) != 1 {
		t.Errorf("expected 1 app, got %d", len(resp.Team.Applications.Nodes))
	}

	// Filter by wrong name
	filter = gql.TeamApplicationsFilter{
		Name: "wrong-name",
	}

	resp, err = client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, filter)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Team.Applications.Nodes) != 0 {
		t.Errorf("expected 0 apps with wrong name, got %d", len(resp.Team.Applications.Nodes))
	}
}

func TestMockClient_GetApplication(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	app, err := client.GetApplication(context.Background(), "team-alpha", "healthy-app", "prod")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if app == nil {
		t.Fatal("expected app, got nil")
	}

	if app.Name != "healthy-app" {
		t.Errorf("expected healthy-app, got %s", app.Name)
	}

	if app.Environment != "prod" {
		t.Errorf("expected prod, got %s", app.Environment)
	}
}

func TestMockClient_GetApplication_NotFound(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	app, err := client.GetApplication(context.Background(), "team-alpha", "nonexistent", "prod")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if app != nil {
		t.Error("expected nil for nonexistent app")
	}
}

func TestMockClient_ListJobs(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	jobs, err := client.ListJobs(context.Background(), "team-alpha")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(jobs) != 2 {
		t.Errorf("expected 2 jobs, got %d", len(jobs))
	}

	// Check job states
	if jobs[0].State != gql.JobStateRunning {
		t.Errorf("expected first job running, got %s", jobs[0].State)
	}
	if jobs[1].State != gql.JobStateCompleted {
		t.Errorf("expected second job completed, got %s", jobs[1].State)
	}
}

func TestMockClient_GetJob(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	job, err := client.GetJob(context.Background(), "team-alpha", "batch-job", "prod")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if job == nil {
		t.Fatal("expected job, got nil")
	}

	if job.Name != "batch-job" {
		t.Errorf("expected batch-job, got %s", job.Name)
	}
}

func TestMockClient_GetJob_NotFound(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	job, err := client.GetJob(context.Background(), "team-alpha", "nonexistent", "prod")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if job != nil {
		t.Error("expected nil for nonexistent job")
	}
}

func TestMockClient_ListEnvironments(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	resp, err := client.ListEnvironments(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	envs := resp.Environments.Nodes
	if len(envs) != 3 {
		t.Errorf("expected 3 environments, got %d", len(envs))
	}

	// Check environment names
	expectedEnvs := map[string]bool{"dev": true, "staging": true, "prod": true}
	for _, env := range envs {
		if !expectedEnvs[env.Name] {
			t.Errorf("unexpected environment: %s", env.Name)
		}
	}
}

func TestMockClient_GetSchema(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	schema, err := client.GetSchema(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if schema == "" {
		t.Error("expected non-empty schema")
	}

	// Check schema contains expected types
	if !strings.Contains(schema, "type Query") {
		t.Error("expected schema to contain 'type Query'")
	}
	if !strings.Contains(schema, "type Team") {
		t.Error("expected schema to contain 'type Team'")
	}
	if !strings.Contains(schema, "type Application") {
		t.Error("expected schema to contain 'type Application'")
	}
}

func TestMockClient_SetScenario(t *testing.T) {
	client := NewMockClient(ScenarioHealthy)

	// Verify healthy scenario
	resp, _ := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
	if resp.Team.Applications.Nodes[0].Name != "healthy-app" {
		t.Error("expected healthy-app in healthy scenario")
	}

	// Switch to crashloop scenario
	client.SetScenario(ScenarioCrashLoop)

	resp, _ = client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
	if resp.Team.Applications.Nodes[0].Name != "crashloop-app" {
		t.Error("expected crashloop-app after switching scenario")
	}
}

func TestMockClient_AllScenarios(t *testing.T) {
	scenarios := []Scenario{
		ScenarioHealthy,
		ScenarioFailingInstance,
		ScenarioCrashLoop,
		ScenarioPending,
		ScenarioHighCPU,
		ScenarioVulnerable,
	}

	for _, scenario := range scenarios {
		t.Run(string(scenario), func(t *testing.T) {
			client := NewMockClient(scenario)

			resp, err := client.ListApplications(context.Background(), "team-alpha", gql.ApplicationOrder{}, gql.TeamApplicationsFilter{})
			if err != nil {
				t.Fatalf("unexpected error for scenario %s: %v", scenario, err)
			}

			if len(resp.Team.Applications.Nodes) == 0 {
				t.Errorf("expected at least 1 app for scenario %s", scenario)
			}
		})
	}
}
