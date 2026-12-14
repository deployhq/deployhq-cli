package commands

import (
	"fmt"
	"io"
	"strings"

	"github.com/deployhq/deployhq-cli/internal/output"
	"github.com/deployhq/deployhq-cli/pkg/sdk"
	"github.com/spf13/cobra"
)

func newDeploymentsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "deployments",
		Aliases: []string{"deployment", "dep"},
		Short:   "Manage deployments",
		Long: `Deployments are individual runs that ship code from your repository to one or more servers. Each deployment has a status, step-by-step logs, and a start/end revision.

Use these commands to create, watch, retry, roll back, and inspect deployments. For the common case — deploying the latest code — the top-level shortcut "dhq deploy" is faster.`,
	}

	cmd.AddCommand(
		newDeploymentsListCmd(),
		newDeploymentsShowCmd(),
		newDeploymentsCreateCmd(),
		newDeploymentsAbortCmd(),
		newDeploymentsRetryCmd(),
		newDeploymentsRollbackCmd(),
		newDeploymentsLogsCmd(),
		newDeploymentsWatchCmd(),
	)

	return cmd
}

func newDeploymentsListCmd() *cobra.Command {
	var page, perPage int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List deployments",
		Example: `  # List recent deployments for a project
  dhq deployments list -p my-app

  # Page through results
  dhq deployments list -p my-app --page 2 --per-page 50

  # JSON output, just identifiers and statuses
  dhq deployments list -p my-app --json identifier,status`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			result, err := client.ListDeployments(cliCtx.Background(), projectID, listOptsFromFlags(page, perPage))
			if err != nil {
				return err
			}

			env := cliCtx.Envelope
			if env.WantsJSON() {
				return env.WriteJSON(output.NewPaginatedResponse(result.Records,
					output.Pagination{
						CurrentPage:  result.Pagination.CurrentPage,
						TotalPages:   result.Pagination.TotalPages,
						TotalRecords: result.Pagination.TotalRecords,
						Offset:       result.Pagination.Offset,
					},
					fmt.Sprintf("%d deployments (page %d/%d)", len(result.Records), result.Pagination.CurrentPage, result.Pagination.TotalPages),
					output.Breadcrumb{Action: "show", Cmd: fmt.Sprintf("dhq deployments show <id> -p %s", projectID)},
					output.Breadcrumb{Action: "deploy", Cmd: fmt.Sprintf("dhq deploy -p %s", projectID)},
				))
			}

			if env.QuietMode {
				identifiers := make([]string, len(result.Records))
				for i, d := range result.Records {
					identifiers[i] = d.Identifier
				}
				env.WriteQuiet(identifiers)
				return nil
			}

			columns := []string{"Identifier", "Status", "Branch", "Deployer", "Queued"}
			rows := make([][]string, len(result.Records))
			for i, d := range result.Records {
				deployer := "-"
				if d.Deployer != nil {
					deployer = *d.Deployer
				}
				queued := "-"
				if d.Timestamps != nil {
					queued = d.Timestamps.QueuedAt
				}
				rows[i] = []string{d.Identifier, output.ColorStatus(d.Status), d.Branch, deployer, queued}
			}
			env.WriteTable(columns, rows)

			if result.Pagination.TotalPages > 1 {
				env.Status("\nPage %d/%d (%d total) — use --page to navigate",
					result.Pagination.CurrentPage,
					result.Pagination.TotalPages,
					result.Pagination.TotalRecords)
			}

			if len(result.Records) > 0 {
				env.Status("\nTip: dhq deployments show %s -p %s", result.Records[0].Identifier, projectID)
			}
			return nil
		},
	}

	addPaginationFlags(cmd, &page, &perPage)
	return cmd
}

func newDeploymentsShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <identifier>",
		Short: "Show deployment details",
		Example: `  # Show full details of a deployment
  dhq deployments show dep-abc123 -p my-app

  # JSON output for piping into jq
  dhq deployments show dep-abc123 -p my-app --json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			dep, err := client.GetDeployment(cliCtx.Background(), projectID, args[0])
			if err != nil {
				return err
			}

			env := cliCtx.Envelope
			if env.WantsJSON() {
				crumbs := []output.Breadcrumb{
					{Action: "logs", Cmd: fmt.Sprintf("dhq deployments logs %s -p %s", dep.Identifier, projectID)},
				}
				if dep.Status == "completed" {
					crumbs = append(crumbs, output.Breadcrumb{Action: "rollback", Cmd: fmt.Sprintf("dhq rollback %s -p %s", dep.Identifier, projectID)})
				}
				if dep.Status == "running" {
					crumbs = append(crumbs, output.Breadcrumb{Action: "abort", Cmd: fmt.Sprintf("dhq deployments abort %s -p %s", dep.Identifier, projectID)})
				}
				return env.WriteJSON(output.NewResponse(dep,
					fmt.Sprintf("Deployment %s: %s", dep.Identifier, dep.Status),
					crumbs...))
			}

			deployer := "-"
			if dep.Deployer != nil {
				deployer = *dep.Deployer
			}

			rows := [][]string{
				{"Identifier", dep.Identifier},
				{"Status", output.ColorStatus(dep.Status)},
				{"Branch", dep.Branch},
				{"Deployer", deployer},
			}

			if dep.StartRevision != nil {
				rows = append(rows, []string{"Start Revision", dep.StartRevision.Ref})
			}
			if dep.EndRevision != nil {
				rows = append(rows, []string{"End Revision", dep.EndRevision.Ref})
			}
			if dep.Timestamps != nil {
				rows = append(rows, []string{"Queued At", dep.Timestamps.QueuedAt})
				if dep.Timestamps.Duration != nil {
					rows = append(rows, []string{"Duration", dep.Timestamps.Duration.String() + "s"})
				}
			}
			rows = append(rows, []string{"Servers", fmt.Sprintf("%d", len(dep.Servers))})

			env.WriteTable([]string{"Field", "Value"}, rows)

			if len(dep.Steps) > 0 {
				env.Status("\nSteps:")
				stepCols := []string{"Step", "Stage", "Status", "Description"}
				stepRows := make([][]string, len(dep.Steps))
				for i, s := range dep.Steps {
					stepRows[i] = []string{s.Step, s.Stage, output.ColorStatus(s.Status), s.Description}
				}
				env.WriteTable(stepCols, stepRows)
			}

			d := dep.Identifier
			env.Status("\nNext commands:")
			env.Status("  dhq deployments logs %s -p %s", d, projectID)
			if dep.Status == "completed" {
				env.Status("  dhq rollback %s -p %s", d, projectID)
			}
			if dep.Status == "running" || dep.Status == "pending" {
				env.Status("  dhq deployments abort %s -p %s", d, projectID)
			}
			return nil
		},
	}
}

func newDeploymentsCreateCmd() *cobra.Command {
	var branch, endRevision, serverID, parentID string
	var copyConfig, runBuild, useCache bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a deployment",
		Long:  "Create a deployment. For most use cases, prefer the `dhq deploy` shortcut, which auto-resolves the server and the branch's tip revision.",
		Example: `  # Create a deployment to a specific server, latest revision auto-resolved
  dhq deployments create -p my-app --server srv-prod

  # Deploy a specific branch and revision to a server group
  dhq deployments create -p my-app --branch develop --revision a1b2c3d --parent grp-staging

  # Skip the build cache for this deployment
  dhq deployments create -p my-app --server srv-prod --use-cache=false`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			// Auto-fetch latest revision if none specified
			if endRevision == "" {
				rev, err := resolveLatestRevision(cliCtx.Background(), client, projectID)
				if err != nil {
					return err
				}
				endRevision = rev
				cliCtx.Envelope.Status("Using latest revision: %s", endRevision)
			}

			req := sdk.DeploymentCreateRequest{
				Branch:           branch,
				EndRevision:      endRevision,
				ServerIdentifier: serverID,
				ParentIdentifier: parentID,
			}
			if cmd.Flags().Changed("copy-config") {
				req.CopyConfigFiles = &copyConfig
			}
			if cmd.Flags().Changed("run-build") {
				req.RunBuildCommands = &runBuild
			}
			if cmd.Flags().Changed("use-cache") {
				req.UseBuildCache = &useCache
			}

			dep, err := client.CreateDeployment(cliCtx.Background(), projectID, req)
			if err != nil {
				return err
			}

			env := cliCtx.Envelope
			if env.WantsJSON() {
				return env.WriteJSON(output.NewResponse(dep,
					fmt.Sprintf("Deployment %s queued", dep.Identifier),
					output.Breadcrumb{Action: "status", Cmd: fmt.Sprintf("dhq deployments show %s -p %s", dep.Identifier, projectID)},
					output.Breadcrumb{Action: "logs", Cmd: fmt.Sprintf("dhq deployments logs %s -p %s", dep.Identifier, projectID)},
				))
			}

			env.Status("Deployment %s queued (status: %s)", dep.Identifier, dep.Status)
			env.Status("\nNext: dhq deployments show %s -p %s", dep.Identifier, projectID)
			return nil
		},
	}

	cmd.Flags().StringVar(&branch, "branch", "", "Branch to deploy")
	cmd.Flags().StringVar(&endRevision, "revision", "", "End revision")
	cmd.Flags().StringVar(&serverID, "server", "", "Server identifier")
	cmd.Flags().StringVar(&parentID, "parent", "", "Parent identifier (server or group)")
	cmd.Flags().BoolVar(&copyConfig, "copy-config", false, "Copy config files")
	cmd.Flags().BoolVar(&runBuild, "run-build", true, "Run build commands")
	cmd.Flags().BoolVar(&useCache, "use-cache", true, "Use build cache")
	return cmd
}

func newDeploymentsRetryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "retry <identifier>",
		Short: "Retry a failed or completed deployment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}
			client, err := cliCtx.Client()
			if err != nil {
				return err
			}
			dep, err := client.RetryDeployment(cliCtx.Background(), projectID, args[0])
			if err != nil {
				return err
			}
			env := cliCtx.Envelope
			if env.WantsJSON() {
				return env.WriteJSON(output.NewResponse(dep,
					fmt.Sprintf("Retry deployment %s queued", dep.Identifier),
					output.Breadcrumb{Action: "status", Cmd: fmt.Sprintf("dhq deployments show %s -p %s", dep.Identifier, projectID)},
					output.Breadcrumb{Action: "logs", Cmd: fmt.Sprintf("dhq deployments logs %s -p %s", dep.Identifier, projectID)},
				))
			}
			env.Status("Retry deployment %s queued (status: %s)", dep.Identifier, dep.Status)
			env.Status("\nNext: dhq deployments show %s -p %s", dep.Identifier, projectID)
			return nil
		},
	}
}

func newDeploymentsAbortCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "abort <identifier>",
		Short: "Abort a running deployment",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			if err := client.AbortDeployment(cliCtx.Background(), projectID, args[0]); err != nil {
				return err
			}
			cliCtx.Envelope.Status("Aborted deployment: %s", args[0])
			return nil
		},
	}
}

func newDeploymentsRollbackCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "rollback <identifier>",
		Short: "Roll back to an earlier completed deployment",
		Long: `Start a new deployment that takes the server back to the given deployment's
revision. Pass the identifier of the earlier, completed deployment you want to
go back to, not the one you want to undo.

The given deployment must be completed and must not be the most recent completed
deployment on its server or group. A failed deployment never counts as
completed, so after a failure the last good deployment is still the most recent
one and can't be rolled back to.

To take a server back to the last good release after a failed deployment,
reverse what the failed run uploaded instead. Read the failed deployment's
start_revision (the last good commit) and end_revision with
"dhq deployments show <failed-id> --json", then deploy the start revision with
the end revision as its starting point:

  dhq deploy -s <server> -r <start_revision> --start-revision <end_revision>

Deploying a fix on its own is not enough: it is compared against the last good
revision, so a file the failed run uploaded and the fix puts back unchanged is
never uploaded again.

This reverses only the latest failure. If several deployments have failed since
the last good release, reverse each of them in turn, newest first.

If the deployment failed before a zero-downtime server's release link was
switched, that server is still on its previous release and needs nothing
undone.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			dep, err := client.RollbackDeployment(cliCtx.Background(), projectID, args[0])
			if err != nil {
				return err
			}

			env := cliCtx.Envelope
			if env.WantsJSON() {
				return env.WriteJSON(output.NewResponse(dep,
					fmt.Sprintf("Rollback deployment %s queued", dep.Identifier),
					output.Breadcrumb{Action: "status", Cmd: fmt.Sprintf("dhq deployments show %s -p %s", dep.Identifier, projectID)},
				))
			}

			env.Status("Rollback deployment %s queued (status: %s)", dep.Identifier, dep.Status)
			return nil
		},
	}
}

func newDeploymentsLogsCmd() *cobra.Command {
	var stepID string

	cmd := &cobra.Command{
		Use:   "logs <deployment-id>",
		Short: "Show deployment step logs",
		Long: `Show a deployment's step logs: each entry's message and, under it, its detail
(command output, the list of excluded files, an error's cause).

Without --step, the logs of every step are printed as text, also when piped;
add --json for JSON. With --step, piped output is JSON, as for other commands.`,
		Example: `  # Show logs for every step of a deployment
  dhq deployments logs dep-abc123 -p my-app

  # Show logs for a single step only
  dhq deployments logs dep-abc123 -p my-app --step step-xyz`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}

			client, err := cliCtx.Client()
			if err != nil {
				return err
			}

			// If no step ID provided, first get the deployment to find steps
			if stepID == "" {
				dep, err := client.GetDeployment(cliCtx.Background(), projectID, args[0])
				if err != nil {
					return err
				}
				// Show logs for all steps that have logs. JSON only with an
				// explicit --json: this has always printed text, also when
				// piped, and scripts grep it. In JSON, always an array (empty
				// when there are no steps yet), and a step whose logs couldn't
				// be read says so rather than being left out.
				asJSON := cliCtx.Envelope.JSONMode && cliCtx.Envelope.WantsJSON() // --table / --quiet still win
				all := []stepLogs{}
				if len(dep.Steps) == 0 && !asJSON {
					cliCtx.Envelope.Status("No steps found for deployment %s", args[0])
					return nil
				}
				for _, step := range dep.Steps {
					if !step.Logs {
						continue
					}
					logs, err := client.GetDeploymentStepLogs(cliCtx.Background(), projectID, args[0], step.Identifier)
					if err != nil {
						if asJSON {
							all = append(all, stepLogs{Step: step.Identifier, Description: step.Description, Status: step.Status,
								Logs: []sdk.DeploymentStepLog{}, Error: err.Error()})
						} else {
							cliCtx.Envelope.Warn("Could not read the logs of %q: %v", step.Description, err)
						}
						continue
					}
					if asJSON {
						all = append(all, stepLogs{Step: step.Identifier, Description: step.Description, Status: step.Status, Logs: logs})
						continue
					}
					cliCtx.Envelope.Status("\n--- %s (%s) ---", step.Description, step.Status)
					printStepLogs(cliCtx.Envelope.Stdout, logs)
				}
				if asJSON {
					return cliCtx.Envelope.WriteJSON(output.NewResponse(all, fmt.Sprintf("Logs for %d steps", len(all))))
				}
				return nil
			}

			logs, err := client.GetDeploymentStepLogs(cliCtx.Background(), projectID, args[0], stepID)
			if err != nil {
				return err
			}

			env := cliCtx.Envelope
			if env.WantsJSON() {
				return env.WriteJSON(output.NewResponse(logs, fmt.Sprintf("%d log entries", len(logs))))
			}

			printStepLogs(env.Stdout, logs)
			return nil
		},
	}

	cmd.Flags().StringVar(&stepID, "step", "", "Specific step identifier")
	return cmd
}

func newDeploymentsWatchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "watch <deployment-id>",
		Short: "Watch a deployment in real-time",
		Example: `  # Watch a deployment until it completes or fails
  dhq deployments watch dep-abc123 -p my-app`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := cliCtx.RequireProject()
			if err != nil {
				return err
			}
			client, err := cliCtx.Client()
			if err != nil {
				return err
			}
			env := cliCtx.Envelope
			env.Status("Watching deployment %s...\n", args[0])
			return watchDeployment(cliCtx.Background(), client, env, projectID, args[0])
		},
	}
}

// printStepLogs prints each log entry's message and, under it, its detail
// (command output, the list of excluded files, an error's cause), as the
// DeployHQ web app and its plain-text log do.
func printStepLogs(w io.Writer, logs []sdk.DeploymentStepLog) {
	for _, log := range logs {
		fmt.Fprintln(w, log.Message) //nolint:errcheck
		if log.Detail != nil {
			if d := strings.TrimRight(*log.Detail, "\n"); strings.TrimSpace(d) != "" {
				fmt.Fprintln(w, d) //nolint:errcheck
			}
		}
	}
}

// stepLogs is one step's logs in 'dhq deployments logs --json' without --step.
type stepLogs struct {
	Step        string                  `json:"step"`
	Description string                  `json:"description"`
	Status      string                  `json:"status"`
	Logs        []sdk.DeploymentStepLog `json:"logs"`
	Error       string                  `json:"error,omitempty"` // set when the logs couldn't be read
}
