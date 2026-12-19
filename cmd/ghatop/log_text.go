package main

import (
	"bufio"
	"fmt"
	"io"
)

// ReadJobLog has already removed terminal control sequences and bounded the
// log window. Keep the run and job IDs visible when names repeat in a matrix.
func writeLogText(out io.Writer, report actionsReport) error {
	w := bufio.NewWriter(out)
	for _, run := range report.Runs {
		for _, job := range run.Jobs {
			log := job.Log
			fmt.Fprintf(w, "== %s / run %d (%s) / job %d (%s) ==\n", report.Repo, run.RunID, run.Workflow, job.JobID, job.Name)
			if log.StepOnly {
				fmt.Fprintln(w, "[failed step only]")
			}
			if log.Truncated {
				fmt.Fprintf(w, "[truncated log, starting at line %d]\n", log.FirstLine)
			}
			for _, line := range log.Lines {
				if _, err := fmt.Fprintln(w, line); err != nil {
					return err
				}
			}
		}
	}
	if report.Truncated {
		fmt.Fprintln(w, "[job limit reached, narrow the selection with --run or --job]")
	}
	return w.Flush()
}
