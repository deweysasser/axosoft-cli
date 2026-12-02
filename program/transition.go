package program

import (
	"context"
	"fmt"
)

// TransitionCmd moves a work item to a new workflow step.
type TransitionCmd struct {
	ID   int    `required:"" help:"Work item ID"`
	Type string `required:"" help:"Item type (feature, task, incident, defect)" enum:"feature,task,incident,defect"`
	Step int    `required:"" help:"Target workflow step ID"`
}

func (cmd *TransitionCmd) Run(ctx context.Context, options *Options) error {
	client, err := newClient(options)
	if err != nil {
		return err
	}

	if err := client.TransitionItem(ctx, cmd.Type, cmd.ID, cmd.Step); err != nil {
		return err
	}

	item, err := client.GetItem(ctx, cmd.ID, cmd.Type)
	if err != nil {
		return fmt.Errorf("transitioned, but re-reading item failed: %w", err)
	}
	if item.Workflow == nil || item.Workflow.ID != cmd.Step {
		got := 0
		if item.Workflow != nil {
			got = item.Workflow.ID
		}
		return fmt.Errorf("transition accepted but %s/%d is at step %d, not %d", cmd.Type, cmd.ID, got, cmd.Step)
	}

	return printJSON(item)
}
