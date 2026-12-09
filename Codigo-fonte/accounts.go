package main

import (
	"fmt"
	"sort"
	"strings"
)

type AccountGroup struct {
	Email       string
	DisplayName string
	Initial     string
	Workspaces  []Profile
}

type ListRowKind int

const (
	RowAccount ListRowKind = iota
	RowWorkspace
)

type AccountListRow struct {
	Kind        ListRowKind
	Group       AccountGroup
	Profile     Profile
	Expanded    bool
	IsLastChild bool
}

func planOrder(plan string) int {
	switch planKey(plan) {
	case "plus":
		return 0
	case "pro":
		return 1
	case "free":
		return 2
	case "go":
		return 3
	case "edu":
		return 4
	case "business":
		return 5
	case "enterprise":
		return 6
	default:
		return 7
	}
}

func isPersonalPlan(plan string) bool {
	switch planKey(plan) {
	case "plus", "pro", "free", "go":
		return true
	default:
		return false
	}
}

func planBadge(plan string) string {
	switch planKey(plan) {
	case "plus":
		return "Conta pessoal (Plus)"
	case "pro":
		return "Conta pessoal (Pro)"
	case "free":
		return "Conta pessoal (Free)"
	case "go":
		return "Conta pessoal (Go)"
	case "business":
		return "Business"
	case "enterprise":
		return "Enterprise"
	case "edu":
		return "Edu"
	default:
		return planLabel(plan)
	}
}

func profilesForEmail(c Catalog, email string) []Profile {
	target := canon(email)
	var out []Profile
	for _, p := range c.Profiles {
		if canon(p.Email) == target {
			out = append(out, p)
		}
	}
	return out
}

func sharedAccountName(profiles []Profile, email string) string {
	local := strings.SplitN(canon(email), "@", 2)[0]
	for _, p := range profiles {
		name := strings.TrimSpace(p.Name)
		if name != "" && isPersonalPlan(p.Plan) && canon(name) != local && canon(name) != canon(p.Workspace) {
			return name
		}
	}
	for _, p := range profiles {
		name := strings.TrimSpace(p.Name)
		if name != "" && canon(name) != local && canon(name) != canon(p.Workspace) {
			return name
		}
	}
	for _, p := range profiles {
		name := strings.TrimSpace(p.Name)
		if name != "" && isPersonalPlan(p.Plan) {
			return name
		}
	}
	for _, p := range profiles {
		if name := strings.TrimSpace(p.Name); name != "" {
			return name
		}
	}
	if local != "" {
		return local
	}
	return email
}

func accountInitial(name string) string {
	r := []rune(strings.TrimSpace(name))
	if len(r) == 0 {
		return "?"
	}
	return strings.ToUpper(string(r[0]))
}

func accountPlanSummary(workspaces []Profile) string {
	var personal []string
	seenPersonal := map[string]bool{}
	counts := map[string]int{}
	var others []string
	seenOther := map[string]bool{}

	for _, p := range workspaces {
		k := planKey(p.Plan)
		if isPersonalPlan(p.Plan) {
			badge := planBadge(p.Plan)
			if !seenPersonal[badge] {
				seenPersonal[badge] = true
				personal = append(personal, badge)
			}
			continue
		}
		if k == "business" || k == "enterprise" || k == "edu" {
			counts[k]++
			continue
		}
		lbl := planLabel(p.Plan)
		if !seenOther[lbl] {
			seenOther[lbl] = true
			others = append(others, lbl)
		}
	}

	var parts []string
	parts = append(parts, personal...)
	if n := counts["business"]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d Business", n))
	}
	if n := counts["enterprise"]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d Enterprise", n))
	}
	if n := counts["edu"]; n > 0 {
		parts = append(parts, fmt.Sprintf("%d Edu", n))
	}
	parts = append(parts, others...)
	return strings.Join(parts, " · ")
}

func buildAccountGroups(c Catalog, workspaceFilter, query string) []AccountGroup {
	byEmail := map[string][]Profile{}
	for _, p := range c.Profiles {
		em := canon(p.Email)
		byEmail[em] = append(byEmail[em], p)
	}

	ws := canon(workspaceFilter)
	q := canon(query)
	var groups []AccountGroup

	for em, all := range byEmail {
		sort.SliceStable(all, func(i, j int) bool {
			a, b := all[i], all[j]
			if planOrder(a.Plan) != planOrder(b.Plan) {
				return planOrder(a.Plan) < planOrder(b.Plan)
			}
			if canon(a.Workspace) != canon(b.Workspace) {
				return canon(a.Workspace) < canon(b.Workspace)
			}
			return a.ID < b.ID
		})

		displayName := sharedAccountName(all, em)
		accountMatch := q == "" || strings.Contains(canon(displayName+" "+em), q)

		var kept []Profile
		for _, p := range all {
			if ws != "" && canon(p.Workspace) != ws {
				continue
			}
			if q != "" && !accountMatch {
				haystack := canon(p.Name + " " + p.Email + " " + p.Workspace + " " + p.Plan + " " + planBadge(p.Plan))
				if !strings.Contains(haystack, q) {
					continue
				}
			}
			kept = append(kept, p)
		}
		if len(kept) == 0 {
			continue
		}
		groups = append(groups, AccountGroup{
			Email:       em,
			DisplayName: displayName,
			Initial:     accountInitial(displayName),
			Workspaces:  kept,
		})
	}

	sort.SliceStable(groups, func(i, j int) bool {
		a, b := groups[i], groups[j]
		if canon(a.DisplayName) != canon(b.DisplayName) {
			return canon(a.DisplayName) < canon(b.DisplayName)
		}
		return a.Email < b.Email
	})
	return groups
}

func flattenAccountGroups(groups []AccountGroup, collapsed map[string]bool) []AccountListRow {
	var rows []AccountListRow
	for _, g := range groups {
		exp := !collapsed[canon(g.Email)]
		rows = append(rows, AccountListRow{
			Kind:     RowAccount,
			Group:    g,
			Expanded: exp,
		})
		if exp {
			for i, p := range g.Workspaces {
				rows = append(rows, AccountListRow{
					Kind:        RowWorkspace,
					Group:       g,
					Profile:     p,
					Expanded:    true,
					IsLastChild: i == len(g.Workspaces)-1,
				})
			}
		}
	}
	return rows
}

func workspaceCountLabel(n int) string {
	if n == 1 {
		return "1 workspace"
	}
	return fmt.Sprintf("%d workspaces", n)
}

func prioritizeConnectedAccount(groups []AccountGroup, connectedEmail string) []AccountGroup {
	target := canon(connectedEmail)
	if target == "" {
		return groups
	}
	var top, rest []AccountGroup
	for _, g := range groups {
		if canon(g.Email) == target {
			top = append(top, g)
		} else {
			rest = append(rest, g)
		}
	}
	return append(top, rest...)
}

func validateLoginMatch(c Catalog, target Profile, actual *Account) (bool, string) {
	if target.ID == "" {
		return true, ""
	}
	title, _ := describeMatch(c, target, actual)
	if title == "Workspace identificado" || title == "E-mail e plano coincidem" {
		return true, ""
	}
	if title == "Workspace ambíguo" {
		if actual != nil && actual.WorkspaceName != "" && canon(actual.WorkspaceName) != canon(target.Workspace) {
			return false, fmt.Sprintf("Você selecionou %s (%s · %s), mas o login conectou no workspace %q.\n\nRefaça o login selecionando o workspace correto.", target.Email, planBadge(target.Plan), target.Workspace, actual.WorkspaceName)
		}
		return true, ""
	}
	actualDesc := "nenhuma conta"
	if actual != nil && actual.Email != "" {
		actualDesc = actual.Email + " (" + planBadge(actual.Plan) + ")"
		if actual.WorkspaceName != "" {
			actualDesc += " · " + actual.WorkspaceName
		}
	}
	return false, fmt.Sprintf("Você selecionou %s (%s · %s), mas o login oficial conectou em %s.\n\nSe o navegador usou outra sessão do ChatGPT, troque de conta/workspace e clique em Entrar no CLI novamente.", target.Email, planBadge(target.Plan), target.Workspace, actualDesc)
}
