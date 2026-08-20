package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/enzojose/code-grove/internal/interactive"
	"github.com/enzojose/code-grove/internal/workspace"
)

type tableColumn struct {
	Header string
	Width  int
}

func printTitle(title string) {
	fmt.Printf("%s\n", title)
}

func printSection(title string) {
	fmt.Printf("\n%s\n", title)
}

func printKeyValue(key string, value any) {
	fmt.Printf("  %-18s %v\n", key+":", value)
}

func printTable(columns []tableColumn, rows [][]string) {
	for i, column := range columns {
		printTableCell(column.Header, column.Width, i == len(columns)-1)
	}
	fmt.Println()
	for i, column := range columns {
		printTableCell(strings.Repeat("-", len(column.Header)), column.Width, i == len(columns)-1)
	}
	fmt.Println()
	for _, row := range rows {
		for i, column := range columns {
			value := ""
			if i < len(row) {
				value = row[i]
			}
			printTableCell(value, column.Width, i == len(columns)-1)
		}
		fmt.Println()
	}
}

func printTableCell(value string, width int, last bool) {
	if last || width <= 0 {
		fmt.Print(value)
		return
	}
	fmt.Printf("%-*s  ", width, value)
}

func printCancelled() {
	fmt.Println("Cancelled.")
}

func handleInteractiveCancel(err error) bool {
	if errors.Is(err, interactive.ErrCancelled) {
		printCancelled()
		return true
	}
	return false
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func workspaceRows(items []workspace.Workspace) [][]string {
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{item.Name, item.Path})
	}
	return rows
}

func printWorkspaceList(items []workspace.Workspace) {
	printTitle("Workspaces")
	if len(items) == 0 {
		fmt.Println("No workspaces found.")
		fmt.Println("Create one with: codegrove create <name>")
		return
	}
	printTable([]tableColumn{{Header: "NAME", Width: 24}, {Header: "PATH"}}, workspaceRows(items))
	fmt.Printf("\nTotal: %d\n", len(items))
}

func workspaceOptionLabel(item workspace.Workspace) string {
	return fmt.Sprintf("%-24s %s", item.Name, item.Path)
}

func projectOptionLabel(name string, path string) string {
	return fmt.Sprintf("%-24s %s", name, path)
}

func removableProjectOptionLabel(project workspace.ProjectInfo) string {
	status := "clean"
	if project.Dirty {
		status = "dirty"
	}
	return fmt.Sprintf("%-24s %-6s %s", project.Name, status, project.Path)
}
