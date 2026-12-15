package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// judgeTree is -mode judge. It judges the files an agent left in tree with
// the checks of the one task -tasks names, for a run that happened outside
// codingbench, such as a replay in the browser. It prints solved, or fails
// with the reason. reportFile holds the last reply of the agent and tapeFile
// its tape, which the tasks with a report check need.
func judgeTree(c *config, tree, reportFile, tapeFile string) error {
	if len(c.taskNames) != 1 || tree == "" {
		return errors.New("judge needs -tasks with one task and -tree")
	}
	var err error
	if c.root, err = filepath.Abs(c.root); err != nil {
		return err
	}
	if _, err := c.taskMetaRead(c.taskNames[0]); err != nil {
		return err
	}
	var report, tape []byte
	if reportFile != "" {
		if report, err = os.ReadFile(reportFile); err != nil {
			return err
		}
	}
	if tapeFile != "" {
		if tape, err = os.ReadFile(tapeFile); err != nil {
			return err
		}
	}
	solved, note := judge(c, c.taskNames[0], tree, string(report), codeToolsRan(tape))
	if solved != "yes" {
		return errors.New(note)
	}
	fmt.Println("solved")
	return nil
}
