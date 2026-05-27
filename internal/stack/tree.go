package stack

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Tree renderiza el árbol de ramas encadenadas en `out`. Si liveState != nil,
// se invoca por cada rama con MR para decorar con el estado (p.ej. "opened"
// o "draft"). Devuelve "" si no hay sugerencias.
func Tree(out io.Writer, repo string, branches map[string]Entry, liveState func(iid int) (label string)) {
	if len(branches) == 0 {
		fmt.Fprintln(out, "No hay ramas encadenadas registradas para este repo.")
		return
	}
	childrenMap := map[string][]string{}
	var roots []string
	for branch, e := range branches {
		if e.Parent == "" {
			roots = append(roots, branch)
			continue
		}
		if _, ok := branches[e.Parent]; !ok {
			roots = append(roots, branch)
			continue
		}
		childrenMap[e.Parent] = append(childrenMap[e.Parent], branch)
	}
	sort.Strings(roots)
	for _, kids := range childrenMap {
		sort.Strings(kids)
	}
	fmt.Fprintf(out, "\nStack tree for: %s\n%s\n", repo, strings.Repeat("─", 50))
	for i, root := range roots {
		printNode(out, root, branches, childrenMap, "", i == len(roots)-1, liveState)
	}
	fmt.Fprintln(out)
}

func printNode(out io.Writer, branch string, branches map[string]Entry, kids map[string][]string, prefix string, isLast bool, liveState func(int) string) {
	connector := "├── "
	if isLast {
		connector = "└── "
	}
	e := branches[branch]
	info := " (sin MR)"
	if e.MRIID > 0 {
		label := ""
		if liveState != nil {
			label = liveState(e.MRIID)
		}
		if label != "" {
			info = fmt.Sprintf(" → !%d [%s]", e.MRIID, label)
		} else {
			info = fmt.Sprintf(" → !%d", e.MRIID)
		}
	}
	fmt.Fprintf(out, "%s%s%s%s\n", prefix, connector, branch, info)
	children := kids[branch]
	newPrefix := prefix + "│   "
	if isLast {
		newPrefix = prefix + "    "
	}
	for i, c := range children {
		printNode(out, c, branches, kids, newPrefix, i == len(children)-1, liveState)
	}
}
