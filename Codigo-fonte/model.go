package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode"
)

const version = "2.3.0"

type Profile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Workspace   string `json:"workspace"`
	Plan        string `json:"plan"`
	WorkspaceID string `json:"workspaceId,omitempty"`
}
type Catalog struct {
	Schema   int       `json:"schema"`
	Profiles []Profile `json:"profiles"`
}
type Account struct {
	Type          string `json:"type"`
	Email         string `json:"email"`
	Plan          string `json:"planType"`
	WorkspaceName string `json:"workspaceName,omitempty"`
	WorkspaceID   string `json:"-"`
}
type AccountResult struct {
	Account          *Account `json:"account"`
	RequiresAuth     bool     `json:"requiresOpenaiAuth"`
	WorkspaceRouting *struct {
		ID string `json:"chatgptAccountId"`
	} `json:"workspaceRouting"`
}

var plans = []string{"Free", "Go", "Plus", "Pro", "Business (Team)", "Enterprise", "Edu", "Outro / desconhecido"}

func canon(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func planKey(s string) string {
	switch canon(s) {
	case "team", "business", "business (team)", "chatgpt team", "chatgpt business":
		return "business"
	case "free", "go", "plus", "pro", "enterprise", "edu":
		return canon(s)
	default:
		return ""
	}
}
func planLabel(s string) string {
	for _, p := range plans {
		if planKey(s) != "" && planKey(s) == planKey(p) {
			return p
		}
	}
	return "Outro / desconhecido"
}
func makeID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func goodText(s string, max int) bool {
	if len([]rune(s)) == 0 || len([]rune(s)) > max {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func normalizeProfile(p Profile) (Profile, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Email = canon(p.Email)
	p.Workspace = strings.TrimSpace(p.Workspace)
	p.Plan = planLabel(p.Plan)
	if !goodText(p.Name, 80) {
		return p, errors.New("Informe um nome de perfil (1 a 80 caracteres).")
	}
	if !goodText(p.Email, 254) {
		return p, errors.New("Informe o e-mail da conta.")
	}
	a, err := mail.ParseAddress(p.Email)
	if err != nil || a.Address != p.Email || !strings.Contains(p.Email, "@") {
		return p, errors.New("Informe um e-mail válido, sem nome adicional.")
	}
	if !goodText(p.Workspace, 120) {
		return p, errors.New("Informe o nome do workspace (por exemplo, Pessoal ou nome da equipe).")
	}
	if p.WorkspaceID != "" && !validWorkspaceID(p.WorkspaceID) {
		return p, errors.New("ID de workspace inválido.")
	}
	if p.ID == "" {
		p.ID, err = makeID()
		if err != nil {
			return p, err
		}
	}
	raw, err := hex.DecodeString(p.ID)
	if err != nil || len(raw) != 16 {
		return p, errors.New("Identificador inválido.")
	}
	return p, nil
}
func (c Catalog) Upsert(p Profile) (Catalog, error) {
	p, err := normalizeProfile(p)
	if err != nil {
		return c, err
	}
	out := Catalog{Schema: 1, Profiles: append([]Profile(nil), c.Profiles...)}
	at := -1
	for i, q := range out.Profiles {
		if p.ID == q.ID {
			at = i
			continue
		}
		if p.WorkspaceID != "" && canon(p.Email) == canon(q.Email) && p.WorkspaceID == q.WorkspaceID {
			return c, errors.New("ID de workspace já vinculado a outro perfil desta conta.")
		}
		if canon(p.Email) == canon(q.Email) && canon(p.Workspace) == canon(q.Workspace) && planKey(p.Plan) == planKey(q.Plan) {
			return c, errors.New("Este e-mail, plano e workspace já estão cadastrados. Edite o perfil existente.")
		}
	}
	if at < 0 {
		out.Profiles = append(out.Profiles, p)
	} else {
		out.Profiles[at] = p
	}
	return out, nil
}
func (c Catalog) Remove(id string) Catalog {
	out := Catalog{Schema: 1, Profiles: []Profile{}}
	for _, p := range c.Profiles {
		if p.ID != id {
			out.Profiles = append(out.Profiles, p)
		}
	}
	return out
}
func decodeCatalog(b []byte) (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.Schema != 1 {
		return c, errors.New("Versão de catálogo não reconhecida.")
	}
	out := Catalog{Schema: 1, Profiles: []Profile{}}
	ids := map[string]bool{}
	for _, p := range c.Profiles {
		if p.ID == "" || ids[p.ID] {
			return c, errors.New("Identificador ausente ou duplicado.")
		}
		ids[p.ID] = true
		var err error
		out, err = out.Upsert(p)
		if err != nil {
			return c, err
		}
	}
	return out, nil
}

// This compares only fields returned by the official CLI. It never asserts that
// a named workspace or an online session is verified; no workspace ID is exposed.
func describeMatch(c Catalog, p Profile, a *Account) (string, string) {
	if a == nil {
		return "Sem conta no CLI", "Use o login oficial do Codex. Nenhum login foi alterado."
	}
	if a.Type != "chatgpt" {
		return "Modo diferente", "O CLI não informou uma conta ChatGPT. Confira o modo de autenticação oficial."
	}
	if !goodText(a.Email, 254) {
		return "Identidade indisponível", "O CLI não informou o e-mail. Não é possível confirmar a conta."
	}
	if canon(p.Email) != canon(a.Email) {
		return "Conta diferente", fmt.Sprintf("O CLI informou %s (%s). Troque pelo seletor/login oficial.", a.Email, planLabel(a.Plan))
	}
	if planKey(a.Plan) == "" || planKey(p.Plan) == "" {
		return "Plano não confirmado", "O e-mail coincide, mas o plano não é verificável. Confira o workspace no Codex."
	}
	if planKey(a.Plan) != planKey(p.Plan) {
		return "Plano diferente", fmt.Sprintf("Mesmo e-mail, mas o CLI informou %s; o cadastro espera %s. Confira o workspace.", planLabel(a.Plan), p.Plan)
	}
	if a.WorkspaceID != "" && p.WorkspaceID != "" {
		if a.WorkspaceID == p.WorkspaceID {
			return "Workspace identificado", "O ID do workspace corresponde ao retornado pelo CLI. O Desktop pode usar outra sessão."
		}
		return "Workspace diferente", "O ID informado pelo CLI não coincide com o deste perfil."
	}
	count := 0
	for _, q := range c.Profiles {
		if canon(q.Email) == canon(a.Email) && planKey(q.Plan) == planKey(a.Plan) {
			count++
		}
	}
	if count > 1 {
		return "Workspace ambíguo", "Mais de um workspace cadastrado tem esse e-mail/plano. Confirme o nome no seletor oficial."
	}
	return "E-mail e plano coincidem", "Confirme o nome do workspace no seletor oficial. O resultado é uma leitura local do CLI, não uma verificação online."
}

// Suggest only a display name and a personal-workspace label. This is a draft,
// never a verified workspace identity, and is not saved without user action.
func draftFromAccount(a *Account) (Profile, error) {
	if a == nil || a.Type != "chatgpt" {
		return Profile{}, errors.New("Nenhuma conta ChatGPT informada pelo CLI.")
	}
	email := canon(a.Email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || !goodText(email, 254) || !strings.Contains(email, "@") {
		return Profile{}, errors.New("O CLI não informou um e-mail válido.")
	}
	name := strings.SplitN(email, "@", 2)[0]
	runes := []rune(name)
	if len(runes) > 80 {
		name = string(runes[:80])
	}
	return Profile{Name: name, Email: email, Plan: planLabel(a.Plan)}, nil
}
func matchingProfiles(c Catalog, a *Account) []Profile {
	var out []Profile
	if a == nil || a.Type != "chatgpt" || planKey(a.Plan) == "" {
		return out
	}
	for _, p := range c.Profiles {
		if canon(p.Email) == canon(a.Email) && planKey(p.Plan) == planKey(a.Plan) {
			out = append(out, p)
		}
	}
	return out
}
