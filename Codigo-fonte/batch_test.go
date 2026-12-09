package main

import (
	"strings"
	"testing"
	"time"
)

func TestBatchJoinedRowsAndCreatesMembers(t *testing.T) {
	c, a, b, p := workspaceFixture(t)
	raw := "a@example.com;indisponível;4%b@example.com;3%;69%c@example.com;indisponível;<1%d@example.com;indisponível;indisponível"
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	batch, e := prepareReportBatch(c, a.Workspace, "02/12/2026", raw, now)
	if e != nil || batch.NewCount != 3 || batch.MissingCount != 1 || len(batch.Rows) != 3 || len(batch.Catalog.Profiles) != 6 || len(c.Profiles) != 3 {
		t.Fatal(batch, e)
	}
	if batch.Rows[0].ProfileID != a.ID || len(batch.Rows[0].Windows) != 1 || !batch.Rows[2].Windows[0].Below {
		t.Fatal(batch.Rows)
	}
	h, n, e := (History{Schema: 1}).AddReport(batch.Rows)
	if e != nil || n != 3 || len(h.ProfileReadings(b, "admin")) != 0 || len(h.ProfileReadings(p, "admin")) != 0 {
		t.Fatal(h, n, e)
	}
	if !strings.Contains(batch.PreviewText(), "[NOVO] d@example.com") {
		t.Fatal(batch.PreviewText())
	}
}
func TestBatchMixedUnavailableAndNoCredentials(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	raw := "Nome\na@example.com\nSemanal 4%\n5 horas Indisponível\nManter Padrão\nOutra\nb@example.com\nSemanal <1%\n5 horas 3%"
	b, e := prepareReportBatch(c, a.Workspace, "02/12/2026", raw, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if e != nil || len(b.Rows) != 2 || b.NewCount != 1 || len(b.Rows[0].Windows) != 1 {
		t.Fatal(b, e)
	}
}
func TestBatchNoMutationOnBadInput(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	for _, raw := range []string{"a@example.com;1%;2%\na@example.com;3%;4%", "b@example.com;3%;5%\nwrong;7%;8%", "b@example.com;101%;0%", "b@example.com;3%;7% garbage", "b@example.com;5;9c@example.com;3;5"} {
		if _, e := prepareReportBatch(c, a.Workspace, "02/12/2026", raw, time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)); e == nil {
			t.Fatal(raw)
		}
		if len(c.Profiles) != 3 {
			t.Fatal(c)
		}
	}
}
func TestBatchAllUnavailableKeepsMembership(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	b, e := prepareReportBatch(c, a.Workspace, "02/12/2026", "x@example.com;indisponível;indisponível", time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	if e != nil || b.NewCount != 1 || len(b.Rows) != 0 || b.MissingCount != 1 {
		t.Fatal(b, e)
	}
}
func TestBatchNormalCSVAndLatestReportSameDay(t *testing.T) {
	c, a, _, _ := workspaceFixture(t)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	b, e := prepareReportBatch(c, a.Workspace, "02/12/2026", "EMAIL;5h;7d\n\"a@example.com\";;4%", now)
	if e != nil || len(b.Rows) != 1 || len(b.Rows[0].Windows) != 1 {
		t.Fatal(b, e)
	}
	h, _, e := (History{Schema: 1}).AddReport(b.Rows)
	if e != nil {
		t.Fatal(e)
	}
	later, e := prepareReportBatch(c, a.Workspace, "02/12/2026", "a@example.com;3%;69%", now.Add(time.Minute))
	if e != nil {
		t.Fatal(e)
	}
	h, _, e = h.AddReport(later.Rows)
	if e != nil {
		t.Fatal(e)
	}
	latest, _ := h.LatestScoped(a)
	if latest == nil || !latest.ImportedAt.Equal(now.Add(time.Minute)) || !strings.Contains(overviewSourceCaption(*latest, now), "antigo") {
		t.Fatal(latest)
	}
}
