package rbac

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRailPlacementPostgres(t *testing.T) {
	db := registryTestDatabase(t)
	ctx := context.Background()
	for _, name := range []string{
		"000026_create_system_rbac_schema.up.sql", "000027_extend_rbac_governance.up.sql",
		"000030_add_realm_role_system_roles.up.sql", "000033_extend_system_launch_behavior.up.sql",
		"000048_application_registry_lifecycle.up.sql", "000059_grandfather_existing_client_lifecycle.up.sql",
		"000038_add_rbac_groups.up.sql", "000061_service_only_system_roles.up.sql",
	} {
		data, err := os.ReadFile(filepath.Join("..", "..", "db", "migrations", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(data)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	service := NewService(NewRepository(db))
	truth, falsity := true, false
	input := UpsertSystemInput{
		ClientID: "rail-app", DisplayName: "Rail App", LaunchURL: "https://rail.example.org",
		SystemType: "external", LaunchMode: "new_tab", Enabled: &truth,
		DisplayInLauncher: &truth, DisplayInSideNav: &falsity, RailPlacement: "Main",
	}
	placement := func() string {
		t.Helper()
		detail, err := service.GetSystem(ctx, "rail-app")
		if err != nil {
			t.Fatal(err)
		}
		return detail.RailPlacement
	}

	created, err := service.UpsertSystem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if created.RailPlacement != "main" || placement() != "main" {
		t.Fatalf("placement not stored: created %q, read %q", created.RailPlacement, placement())
	}

	// Callers that do not know the placement (Keycloak sync, manifest import) keep it.
	input.RailPlacement = ""
	if _, err := service.UpsertSystem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if got := placement(); got != "main" {
		t.Fatalf("empty placement replaced the stored one: %q", got)
	}

	// A change without navigation or authenticated launch URL still lands.
	input.RailPlacement = "more"
	if _, err := service.UpsertSystem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if got := placement(); got != "more" {
		t.Fatalf("placement change lost: %q", got)
	}

	input.RailPlacement = "sidebar"
	if _, err := service.UpsertSystem(ctx, input); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown placement accepted: %v", err)
	}
}
