package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"text/tabwriter"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
)

func engineeringCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "engineering",
		Short: "Engineering workflow utilities",
	}
	cmd.AddCommand(migrateWorkflowStatusCmd())
	return cmd
}

func migrateWorkflowStatusCmd() *cobra.Command {
	var dryRun bool
	var batchSize int

	cmd := &cobra.Command{
		Use:   "migrate-workflow-status",
		Short: "Backfill engineering subtasks from task workflow status metadata",
		RunE: func(cmd *cobra.Command, args []string) error {
			dsn, err := resolveDSN()
			if err != nil {
				return err
			}

			db, err := sql.Open("pgx", dsn)
			if err != nil {
				return fmt.Errorf("connect: %w", err)
			}
			defer db.Close()

			report, err := engineering.BackfillFromWorkflowStatus(context.Background(), db, engineering.BackfillOptions{
				DryRun:    dryRun,
				BatchSize: batchSize,
			})
			if err != nil {
				return err
			}

			printBackfillReport(report, dryRun)
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "simulate the migration without writing changes")
	cmd.Flags().IntVar(&batchSize, "batch-size", 500, "number of tasks to scan per batch")

	return cmd
}

func printBackfillReport(report engineering.BackfillReport, dryRun bool) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	mode := "applied"
	if dryRun {
		mode = "dry-run"
	}
	fmt.Fprintf(tw, "Mode\t%s\n", mode)
	fmt.Fprintf(tw, "Total scanned\t%d\n", report.TotalScanned)
	fmt.Fprintf(tw, "Migrated\t%d\n", report.Migrated)
	fmt.Fprintf(tw, "Skipped already migrated\t%d\n", report.SkippedAlreadyMigrated)
	fmt.Fprintf(tw, "Skipped no workflow status\t%d\n", report.SkippedNoWorkflowStatus)
	fmt.Fprintf(tw, "Errors\t%d\n", report.Errors)
	_ = tw.Flush()

	if len(report.ErrorDetails) == 0 {
		return
	}
	fmt.Fprintln(os.Stdout)
	for _, item := range report.ErrorDetails {
		fmt.Fprintf(os.Stdout, "%s: %s\n", item.TaskID, item.Error)
	}
}
