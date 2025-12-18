package kube

import (
	"fmt"
	"sort"
	"strings"
)

type PodRow struct {
	Namespace string
	Name      string
	Ready     string
	Status    string
	Node      string
	Age       string
}

func TableGrouped(rows []PodRow) string {
	// group by namespace
	nsMap := map[string][]PodRow{}
	for _, r := range rows {
		nsMap[r.Namespace] = append(nsMap[r.Namespace], r)
	}

	namespaces := make([]string, 0, len(nsMap))
	for ns := range nsMap {
		namespaces = append(namespaces, ns)
	}
	sort.Strings(namespaces)

	var b strings.Builder
	for _, ns := range namespaces {
		list := nsMap[ns]
		sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })

		b.WriteString(fmt.Sprintf("\nNAMESPACE: %s\n", ns))
		b.WriteString("NAME\tREADY\tSTATUS\tNODE\tAGE\n")
		for _, r := range list {
			b.WriteString(fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n",
				r.Name, r.Ready, r.Status, r.Node, r.Age))
		}
	}
	return strings.TrimSpace(b.String()) + "\n"
}
