//go:build windows

package main

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var sourceKeys = []string{"cli", "admin", "legacy"}
var sourceLabels = []string{"CLI · workspace vinculado", "Relatório administrativo", "Legado · sem ID de workspace"}

func selectedSource() string {
	i, _, _ := send.Call(controls["source"], CB_GETCURSEL, 0, 0)
	if i < uintptr(len(sourceKeys)) {
		return sourceKeys[i]
	}
	return "cli"
}
func historyRecords() []UsageSnapshot {
	if p, ok := lookup(selected); ok {
		return history.ProfileReadings(p, selectedSource())
	}
	if selectedSource() == "legacy" && current != nil && currentError == "" {
		return history.For(current.Email, current.Plan)
	}
	return nil
}
func chooseHistorySource() {
	if p, ok := lookup(selected); ok {
		if _, key := history.LatestScoped(p); key != "" {
			for i, k := range sourceKeys {
				if k == key {
					send.Call(controls["source"], CB_SETCURSEL, uintptr(i), 0)
					return
				}
			}
		}
		if len(history.ProfileReadings(p, "legacy")) > 0 {
			send.Call(controls["source"], CB_SETCURSEL, 2, 0)
			return
		}
	}
	send.Call(controls["source"], CB_SETCURSEL, 0, 0)
}
func sourceName() string {
	switch selectedSource() {
	case "admin":
		return "Relatório administrativo"
	case "legacy":
		return "Legado · sem ID de workspace"
	default:
		return "CLI · workspace vinculado"
	}
}
func profileCardSnapshot(p Profile) (*UsageSnapshot, string) {
	s, kind := history.LatestScoped(p)
	// Legacy business observations are never shown as an individual workspace.
	if s == nil && planKey(p.Plan) != "business" && len(history.ProfileReadings(p, "legacy")) > 0 {
		r := history.ProfileReadings(p, "legacy")
		v := r[len(r)-1]
		return &v, "legacy"
	}
	return s, kind
}
func initReports() {
	button("navReports", "Relatórios", ID_NAV_REPORTS)
	button("bindWorkspace", "Vincular workspace do CLI", ID_BIND_WORKSPACE)
	label("reportTitle", "Importar relatório administrativo", sectionFont)
	label("reportIntro", "Use apenas os dados de uso que você tem permissão para consultar. Nenhuma sessão será alterada.", baseFont)
	label("reportWorkspaceLabel", "Workspace do painel administrativo (nome exato)", smallFont)
	edit("reportWorkspace", ID_REPORT_WORKSPACE, 120)
	label("reportDateLabel", "Data de referência UTC · DD/MM/AAAA", smallFont)
	edit("reportDate", ID_REPORT_DATE, 10)
	send.Call(controls["reportDate"], 0x1501, 1, ptr(u16("Ex.: 02/12/2026")))
	label("reportRowsLabel", "Cole as linhas visíveis do painel ou use e-mail;5h usado;semanal usado", smallFont)
	add("reportRows", "EDIT", "", WS_BORDER|WS_TABSTOP|WS_VSCROLL|0x0004|0x0040|0x1000, ID_REPORT_ROWS, baseFont)
	send.Call(controls["reportRows"], 0xC5, 24000, 0)
	label("reportExample", "Ex.: pessoa@exemplo.com;49%;69%  |  aceita <1% e indisponível.", smallFont)
	label("reportNote", "A prévia identifica membros novos. A data é a do painel, não a de hoje.", baseFont)
	button("reportImport", "Revisar relatório", ID_REPORT_IMPORT)
	button("reportImage", "Ler imagem", ID_REPORT_IMAGE)
	button("reportCancel", "Voltar à edição", ID_REPORT_CANCEL)
	button("reportOpen", "Abrir ChatGPT", ID_CHAT)
	add("source", "COMBOBOX", "", WS_TABSTOP|WS_VSCROLL|0x0003|0x0010|0x0200, ID_HISTORY_SOURCE, baseFont)
	for _, v := range sourceLabels {
		send.Call(controls["source"], CB_ADDSTRING, 0, ptr(u16(v)))
	}
	send.Call(controls["source"], CB_SETCURSEL, 0, 0)
}
func reportText() (string, error) {
	h := controls["reportRows"]
	n, _, _ := getLen.Call(h)
	if n > 24000 {
		return "", fmt.Errorf("Relatório muito grande.")
	}
	b := make([]uint16, int(n)+1)
	getText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	return syscall.UTF16ToString(b), nil
}

var previewBatch *ReportBatch
var previewRaw string
var previewCatalog Catalog

func cancelReportPreview() {
	if previewBatch == nil {
		return
	}
	previewBatch = nil
	send.Call(controls["reportRows"], 0xCF, 0, 0) // EM_SETREADONLY
	text(controls["reportRows"], previewRaw)
	previewRaw = ""
	for _, k := range []string{"reportWorkspace", "reportDate", "reportImage"} {
		setEnabled(k, true)
	}
	text(controls["reportImport"], "Revisar relatório")
	text(controls["reportNote"], "Revise os dados. A data é a do painel, não a de hoje.")
	layoutPages()
}
func importReport() {
	if historyError != "" {
		mb("Histórico indisponível. O arquivo original não será substituído.", 0x30)
		return
	}
	if previewBatch == nil {
		raw, e := reportText()
		if e != nil {
			mb(e.Error(), 0x30)
			return
		}
		batch, e := prepareReportBatch(catalog, str(controls["reportWorkspace"]), str(controls["reportDate"]), raw, time.Now())
		if e != nil {
			mb(e.Error(), 0x30)
			return
		}
		previewRaw = raw
		previewCatalog = catalog
		previewBatch = &batch
		send.Call(controls["reportRows"], 0xCF, 1, 0)
		text(controls["reportRows"], batch.PreviewText())
		for _, k := range []string{"reportWorkspace", "reportDate", "reportImage"} {
			setEnabled(k, false)
		}
		text(controls["reportImport"], "Confirmar importação")
		text(controls["reportNote"], "PRÉVIA · Confirme e-mail, workspace, data e percentuais. NOVO cria somente cadastro local.")
		layoutPages()
		return
	}
	batch := *previewBatch
	if !sameCatalog(previewCatalog, catalog) {
		cancelReportPreview()
		mb("O catálogo mudou. Revise o relatório novamente.", 0x30)
		return
	}
	next, added, e := history.AddReport(batch.Rows)
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	if added == 0 && batch.NewCount == 0 {
		cancelReportPreview()
		mb("Nenhuma leitura ou perfil novo. Os registros existentes foram preservados.", 0x40)
		return
	}
	if mb(fmt.Sprintf("Confirmar %d novo(s) perfil(is) e %d leitura(s) de %s?\nReferência: %s UTC. %d sem percentuais; %d duplicadas ignoradas.\n\nConfirme que os dados pertencem a esse workspace e que você tem autorização. Não são cotas ao vivo.", batch.NewCount, added, batch.Workspace, batch.Date, batch.MissingCount, len(batch.Rows)-added), 0x24) != 6 {
		return
	}
	// Catalog first; never create history referring to a missing profile. If the
	// second save fails, the new profiles remain valid, and a fresh preview can retry.
	if batch.NewCount > 0 {
		if e = saveCatalog(batch.Catalog); e != nil {
			mb("Nenhum relatório salvo. Catálogo anterior preservado.\n"+e.Error(), 0x30)
			return
		}
		catalog = batch.Catalog
	}
	if added > 0 {
		if e = saveHistory(next); e != nil {
			cancelReportPreview()
			rebuild(selected)
			refreshOverview()
			mb("Histórico anterior preservado. Os novos cadastros, se houver, foram salvos. Revise e tente importar novamente.\n"+e.Error(), 0x30)
			return
		}
		history = next
	}
	cancelReportPreview()
	text(controls["reportRows"], "")
	rebuild(selected)
	refreshHistoryView()
	refreshOverview()
	invalidate.Call(controls["list"], 0, 1)
	text(controls["reportNote"], fmt.Sprintf("%d novo(s) perfil(is) · %d leitura(s) importada(s) · %d sem percentuais.", batch.NewCount, added, batch.MissingCount))
	mb("Relatório salvo localmente. Nenhuma sessão foi alterada.", 0x40)
}
func bindCurrentWorkspace() {
	p, ok := lookup(selected)
	if !ok || busy || signingIn || currentError != "" || current == nil {
		return
	}
	// A fresh read is required shortly before explicitly linking a verified ID.
	if currentAt.IsZero() || time.Since(currentAt) > 2*time.Minute {
		mb("Clique em Verificar conta antes de vincular o workspace.", 0x30)
		return
	}
	next, e := bindProfile(catalog, p, current)
	if e != nil {
		mb(e.Error(), 0x30)
		return
	}
	if mb("Vincular o ID retornado pelo CLI ao perfil "+p.Workspace+"?\nConfirme que o nome corresponde ao workspace que você selecionou no cliente oficial. Os dados antigos sem ID continuam separados.", 0x24) != 6 {
		return
	}
	if e = saveCatalog(next); e != nil {
		mb("Vínculo não salvo. "+e.Error(), 0x30)
		return
	}
	catalog = next
	if q, ok := lookup(selected); ok {
		loadForm(q)
	}
	rebuild(selected)
	refreshHistoryView()
	mb("Workspace vinculado. O histórico com esse ID pode ser exibido separadamente.", 0x40)
}
