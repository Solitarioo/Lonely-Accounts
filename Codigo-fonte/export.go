package main

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"
)

func csvText(s string) string {
	if strings.HasPrefix(s, "=") || strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") || strings.HasPrefix(s, "@") || strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") {
		return "'" + s
	}
	return s
}
func writeHistoryCSV(dst io.Writer, records []UsageSnapshot) error {
	w := csv.NewWriter(dst)
	w.Comma = ';'
	if e := w.Write([]string{"data_utc", "email", "plano", "workspace_verificado", "janela_minutos", "percentual_usado", "renovacao_utc", "workspace", "workspace_id_cli", "fonte", "qualificador", "importado_utc", "perfil_local_id"}); e != nil {
		return e
	}
	for _, s := range records {
		for _, v := range s.Windows {
			r := ""
			if v.ResetAt > 0 {
				r = time.Unix(v.ResetAt, 0).UTC().Format(time.RFC3339)
			}
			verified, source, qualifier, imported := "não", "CLI legado", "=", ""
			if s.WorkspaceID != "" {
				verified = "sim"
				source = "CLI"
			}
			if s.Source == adminSource {
				source = "Relatório administrativo"
				imported = s.ImportedAt.UTC().Format(time.RFC3339)
			}
			if v.Below {
				qualifier = "<"
			}
			if e := w.Write([]string{s.At.UTC().Format(time.RFC3339), csvText(s.Email), planLabel(s.Plan), verified, strconv.FormatInt(v.Minutes, 10), strconv.FormatFloat(v.Used, 'f', 2, 64), r, csvText(s.Workspace), csvText(s.WorkspaceID), source, qualifier, imported, csvText(s.ProfileID)}); e != nil {
				return e
			}
		}
	}
	w.Flush()
	return w.Error()
}
