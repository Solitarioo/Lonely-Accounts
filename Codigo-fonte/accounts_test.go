package main

import (
	"testing"
	"time"
)

func TestUnifiedAccountGroupsMultiBusinessAndPlus(t *testing.T) {
	c := Catalog{Schema: 1}
	var err error
	inputs := []Profile{
		{Name: "Maria Silva", Email: "maria@example.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "maria", Email: "MARIA@example.com", Workspace: "Acme Corp", Plan: "Business"},
		{Name: "maria", Email: "maria@example.com", Workspace: "Beta Labs", Plan: "Team", WorkspaceID: "ws-beta-123"},
		{Name: "Carlos", Email: "carlos@example.com", Workspace: "Pessoal", Plan: "Free"},
	}
	for _, p := range inputs {
		c, err = c.Upsert(p)
		if err != nil {
			t.Fatal(err)
		}
	}

	groups := buildAccountGroups(c, "", "")
	if len(groups) != 2 {
		t.Fatalf("expected 2 account groups, got %d", len(groups))
	}

	var maria AccountGroup
	for _, g := range groups {
		if g.Email == "maria@example.com" {
			maria = g
		}
	}
	if maria.DisplayName != "Maria Silva" || maria.Initial != "M" {
		t.Fatalf("unexpected shared identity: %+v", maria)
	}
	if len(maria.Workspaces) != 3 {
		t.Fatalf("expected 3 workspaces for Maria, got %d", len(maria.Workspaces))
	}
	// Personal Plus must come before Business workspaces.
	if planKey(maria.Workspaces[0].Plan) != "plus" {
		t.Fatalf("expected Plus first, got %s", maria.Workspaces[0].Plan)
	}
	if maria.Workspaces[2].WorkspaceID != "ws-beta-123" {
		t.Fatalf("expected WorkspaceID preserved, got %q", maria.Workspaces[2].WorkspaceID)
	}
	if summary := accountPlanSummary(maria.Workspaces); summary != "Conta pessoal (Plus) · 2 Business" {
		t.Fatalf("unexpected plan summary: %q", summary)
	}
}

func TestExpandCollapseAndFilters(t *testing.T) {
	c := Catalog{Schema: 1}
	for _, p := range []Profile{
		{Name: "Ana", Email: "ana@example.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "ana", Email: "ana@example.com", Workspace: "Org 1", Plan: "Business"},
		{Name: "ana", Email: "ana@example.com", Workspace: "Org 2", Plan: "Business"},
	} {
		var err error
		c, err = c.Upsert(p)
		if err != nil {
			t.Fatal(err)
		}
	}

	groups := buildAccountGroups(c, "", "")
	collapsed := map[string]bool{}

	// Expanded by default: 1 header + 3 workspaces = 4 rows
	rows := flattenAccountGroups(groups, collapsed)
	if len(rows) != 4 || rows[0].Kind != RowAccount || !rows[0].Expanded || !rows[3].IsLastChild {
		t.Fatalf("unexpected expanded rows: %+v", rows)
	}

	// Collapsed: only 1 header row
	collapsed["ana@example.com"] = true
	rows = flattenAccountGroups(groups, collapsed)
	if len(rows) != 1 || rows[0].Kind != RowAccount || rows[0].Expanded {
		t.Fatalf("unexpected collapsed rows: %+v", rows)
	}

	// Filter by workspace
	filtered := buildAccountGroups(c, "Org 2", "")
	if len(filtered) != 1 || len(filtered[0].Workspaces) != 1 || filtered[0].Workspaces[0].Workspace != "Org 2" {
		t.Fatalf("unexpected workspace filter result: %+v", filtered)
	}
	// Shared display name is preserved even when filtering to a Business workspace
	if filtered[0].DisplayName != "Ana" {
		t.Fatalf("expected shared display name Ana, got %q", filtered[0].DisplayName)
	}
}

func TestReportImportLinksNewWorkspaceToExistingAccount(t *testing.T) {
	c := Catalog{Schema: 1}
	c, err := c.Upsert(Profile{Name: "João Pedro", Email: "joao@example.com", Workspace: "Pessoal", Plan: "Plus"})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	batch, err := prepareReportBatch(c, "Empresa Nova", "09/12/2026", "joao@example.com;35%;60%", now)
	if err != nil {
		t.Fatal(err)
	}
	if batch.NewCount != 1 || len(batch.Rows) != 1 {
		t.Fatalf("unexpected batch counts: new=%d rows=%d", batch.NewCount, len(batch.Rows))
	}

	groups := buildAccountGroups(batch.Catalog, "", "")
	if len(groups) != 1 {
		t.Fatalf("expected 1 unified account group after report import, got %d", len(groups))
	}
	if groups[0].DisplayName != "João Pedro" || len(groups[0].Workspaces) != 2 {
		t.Fatalf("unexpected unified group after report import: %+v", groups[0])
	}
	if groups[0].Workspaces[1].Name != "João Pedro" || groups[0].Workspaces[1].Workspace != "Empresa Nova" {
		t.Fatalf("expected inherited display name on new workspace: %+v", groups[0].Workspaces[1])
	}
}

func TestSixAccountsTwoBusinessWorkspacesPlusAndFree(t *testing.T) {
	c := Catalog{Schema: 1}
	now := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	h := History{Schema: 1}

	seed := []Profile{
		// Admins (each has personal Plus + their own Business workspace)
		{Name: "Julio (você)", Email: "cesinha.juli@gmail.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "Julio (você)", Email: "cesinha.juli@gmail.com", Workspace: "Workspace Julio", Plan: "Business"},
		{Name: "Yumi (você)", Email: "yumizinha2005@gmail.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "Yumi (você)", Email: "yumizinha2005@gmail.com", Workspace: "Workspace Yumi", Plan: "Business"},
		// Shared members in both Business workspaces (one has Free personal, others have Plus)
		{Name: "Fih do Gpt", Email: "fihdogpt@gmail.com", Workspace: "Pessoal", Plan: "Free"},
		{Name: "Fih do Gpt", Email: "fihdogpt@gmail.com", Workspace: "Workspace Julio", Plan: "Business"},
		{Name: "Fih do Gpt", Email: "fihdogpt@gmail.com", Workspace: "Workspace Yumi", Plan: "Business"},
		{Name: "Julio", Email: "gptjunior123@gmail.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "Julio", Email: "gptjunior123@gmail.com", Workspace: "Workspace Julio", Plan: "Business"},
		{Name: "Julio", Email: "gptjunior123@gmail.com", Workspace: "Workspace Yumi", Plan: "Business"},
		{Name: "Julio césar", Email: "labgames805@gmail.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "Julio césar", Email: "labgames805@gmail.com", Workspace: "Workspace Julio", Plan: "Business"},
		{Name: "Julio césar", Email: "labgames805@gmail.com", Workspace: "Workspace Yumi", Plan: "Business"},
		{Name: "Lonely Zin", Email: "lonelysyz@gmail.com", Workspace: "Pessoal", Plan: "Plus"},
		{Name: "Lonely Zin", Email: "lonelysyz@gmail.com", Workspace: "Workspace Julio", Plan: "Business"},
		{Name: "Lonely Zin", Email: "lonelysyz@gmail.com", Workspace: "Workspace Yumi", Plan: "Business"},
	}

	for _, p := range seed {
		var err error
		c, err = c.Upsert(p)
		if err != nil {
			t.Fatal(err)
		}
	}

	groups := buildAccountGroups(c, "", "")
	if len(groups) != 6 {
		t.Fatalf("expected 6 unified accounts, got %d", len(groups))
	}
	if distinctAccounts(c) != 6 || len(c.Profiles) != 16 {
		t.Fatalf("expected 6 accounts / 16 profiles, got %d / %d", distinctAccounts(c), len(c.Profiles))
	}

	// Import admin report for Workspace Julio (5 members) and Workspace Yumi (5 members)
	rowsJ, _, err := parseAdminReport(c, "Workspace Julio", "09/12/2026",
		"cesinha.juli@gmail.com;12%;34%\nfihdogpt@gmail.com;20%;40%\ngptjunior123@gmail.com;5%;15%\nlabgames805@gmail.com;50%;70%\nlonelysyz@gmail.com;80%;90%", now)
	if err != nil {
		t.Fatal(err)
	}
	h, addedJ, err := h.AddReport(rowsJ)
	if err != nil || addedJ != 5 {
		t.Fatalf("Workspace Julio import failed: added=%d err=%v", addedJ, err)
	}

	rowsY, _, err := parseAdminReport(c, "Workspace Yumi", "09/12/2026",
		"yumizinha2005@gmail.com;10%;20%\nfihdogpt@gmail.com;30%;45%\ngptjunior123@gmail.com;15%;25%\nlabgames805@gmail.com;60%;75%\nlonelysyz@gmail.com;70%;85%", now)
	if err != nil {
		t.Fatal(err)
	}
	h, addedY, err := h.AddReport(rowsY)
	if err != nil || addedY != 5 {
		t.Fatalf("Workspace Yumi import failed: added=%d err=%v", addedY, err)
	}

	// Verify individual workspace readings are kept separate for the same email
	var fihGroup AccountGroup
	for _, g := range groups {
		if g.Email == "fihdogpt@gmail.com" {
			fihGroup = g
		}
	}
	if len(fihGroup.Workspaces) != 3 || accountPlanSummary(fihGroup.Workspaces) != "Conta pessoal (Free) · 2 Business" {
		t.Fatalf("unexpected Fih do Gpt group: %+v", fihGroup)
	}
	rJ := h.ProfileReadings(fihGroup.Workspaces[1], "admin")
	rY := h.ProfileReadings(fihGroup.Workspaces[2], "admin")
	if len(rJ) != 1 || len(rY) != 1 || rJ[0].Windows[0].Used != 20 || rY[0].Windows[0].Used != 30 {
		t.Fatalf("workspace histories mixed up: J=%+v Y=%+v", rJ, rY)
	}

	// Connected CLI account is prioritized to the top
	prioritized := prioritizeConnectedAccount(groups, "yumizinha2005@gmail.com")
	if len(prioritized) != 6 || prioritized[0].Email != "yumizinha2005@gmail.com" {
		t.Fatalf("expected connected account at top, got %+v", prioritized[0])
	}

	// Post-login validation catches wrong account, wrong plan, or wrong workspace
	target := c.Profiles[5] // fihdogpt@gmail.com, Workspace Julio, Business
	if ok, _ := validateLoginMatch(c, target, &Account{Type: "chatgpt", Email: "cesinha.juli@gmail.com", Plan: "team", WorkspaceName: "Workspace Julio"}); ok {
		t.Fatal("expected mismatch for wrong email")
	}
	if ok, _ := validateLoginMatch(c, target, &Account{Type: "chatgpt", Email: "fihdogpt@gmail.com", Plan: "free"}); ok {
		t.Fatal("expected mismatch for wrong plan")
	}
	if ok, _ := validateLoginMatch(c, target, &Account{Type: "chatgpt", Email: "fihdogpt@gmail.com", Plan: "team", WorkspaceName: "Workspace Yumi"}); ok {
		t.Fatal("expected mismatch for wrong workspace")
	}
	if ok, msg := validateLoginMatch(c, target, &Account{Type: "chatgpt", Email: "fihdogpt@gmail.com", Plan: "team", WorkspaceName: "Workspace Julio"}); !ok {
		t.Fatalf("expected valid match, got: %s", msg)
	}
}

func TestChromeProfileMatching(t *testing.T) {
	localState := []byte(`{
		"profile": {
			"info_cache": {
				"Default": {"name": "Julio", "user_name": "cesinha.juli@gmail.com"},
				"Profile 2": {"name": "Yumi", "user_name": "yumizinha2005@gmail.com"},
				"Profile 5": {"name": "Lonely", "user_name": "lonelysyz@gmail.com"}
			}
		}
	}`)
	profiles := parseChromeProfiles(localState)
	if len(profiles) != 3 {
		t.Fatalf("expected 3 chrome profiles, got %d", len(profiles))
	}
	p, ok := matchChromeProfile(profiles, "YUMIZINHA2005@gmail.com")
	if !ok || p.Dir != "Profile 2" || p.Name != "Yumi" {
		t.Fatalf("unexpected chrome profile match: %+v ok=%v", p, ok)
	}
	if _, ok := matchChromeProfile(profiles, "naoexiste@gmail.com"); ok {
		t.Fatal("unexpected match for unknown email")
	}
}

