// CLI tool for managing vrote deployments
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"text/tabwriter"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
)

const usage = `vrote-cli — manage vrote deployments

Usage:
  vrote-cli <command> [flags]

Commands:
  add     Add a new project to deploy
  list    List all registered projects
  remove  Remove a project by ID

Run 'vrote-cli <command> -h' for command-specific flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(1)
	}

	if err := db.Open(); err != nil {
		slog.Error("Failed to open DB", "err", err)
		os.Exit(1)
	}
	if err := db.Init(); err != nil {
		slog.Error("Failed to initialise DB schema", "err", err)
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add":
		cmdAdd(os.Args[2:])
	case "list":
		cmdList()
	case "remove":
		cmdRemove(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		fmt.Print(usage)
		os.Exit(1)
	}
}

// ---------- add ----------

func cmdAdd(args []string) {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	name := fs.String("name", "", "Project name (default: repo URL)")
	branch := fs.String("branch", "main", "Branch to track")
	keyFile := fs.String("key", "", "Path to SSH private deploy key (leave empty for public HTTPS repos)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: vrote-cli add [flags] <repo-url>")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	repoURL := fs.Arg(0)
	projectName := *name
	if projectName == "" {
		projectName = repoURL
	}

	var deployKey string
	if *keyFile != "" {
		data, err := os.ReadFile(*keyFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading key file: %v\n", err)
			os.Exit(1)
		}
		deployKey = string(data)
	}

	result, err := db.DB.Exec(
		"INSERT INTO projects (name, git_repo_ssh_link, git_branch, private_repo_deploy_key) VALUES (?, ?, ?, ?)",
		projectName, repoURL, *branch, deployKey,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error inserting project: %v\n", err)
		os.Exit(1)
	}

	id, _ := result.LastInsertId()
	fmt.Printf("✓ Added project #%d %q tracking %q on branch %q\n", id, projectName, repoURL, *branch)
	fmt.Println("  The server will pick it up and deploy within the next round (15s).")
}

// ---------- list ----------

func cmdList() {
	rows, err := db.DB.Query(
		"SELECT id, name, git_repo_ssh_link, git_branch, last_sha, container_id FROM projects",
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error querying projects: %v\n", err)
		os.Exit(1)
	}
	defer rows.Close()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tREPO\tBRANCH\tLAST SHA\tCONTAINER")

	count := 0
	for rows.Next() {
		var id int
		var name, repo, branch, lastSHA, containerID string
		if err := rows.Scan(&id, &name, &repo, &branch, &lastSHA, &containerID); err != nil {
			fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
			continue
		}
		shortSHA := lastSHA
		if len(shortSHA) > 8 {
			shortSHA = shortSHA[:8]
		}
		if shortSHA == "" {
			shortSHA = "(pending)"
		}
		shortContainer := containerID
		if len(shortContainer) > 12 {
			shortContainer = shortContainer[:12]
		}
		if shortContainer == "" {
			shortContainer = "(none)"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", id, name, repo, branch, shortSHA, shortContainer)
		count++
	}
	w.Flush()

	if count == 0 {
		fmt.Println("No projects registered. Use 'vrote-cli add <repo-url>' to add one.")
	}
}

// ---------- remove ----------

func cmdRemove(args []string) {
	fs := flag.NewFlagSet("remove", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: vrote-cli remove <id>")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(1)
	}

	id := fs.Arg(0)
	res, err := db.DB.Exec("DELETE FROM projects WHERE id = ?", id)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error removing project: %v\n", err)
		os.Exit(1)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		fmt.Fprintf(os.Stderr, "no project found with id %s\n", id)
		os.Exit(1)
	}
	fmt.Printf("✓ Removed project #%s\n", id)
	fmt.Println("  Note: the running container (if any) was NOT stopped automatically.")
}
