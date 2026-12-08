package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/SteelCompendium/steel-etl/internal/pipeline"
)

var pinIDsCmd = &cobra.Command{
	Use:   "pin-ids [file]",
	Short: "Write each section's derived @id into its annotation",
	Long: `Add an explicit @id to every typed annotation that lacks one, using the id
its parser derives today (usually a slug of the heading).

Run it on the English source before translating: a translated heading would
otherwise derive a new id and change the section's SCC code. The pinned file
classifies exactly like the original.`,
	Args: cobra.ExactArgs(1),
	RunE: runPinIDs,
}

func init() {
	pinIDsCmd.Flags().StringP("output", "o", "", "output file path (default: stdout)")
}

func runPinIDs(cmd *cobra.Command, args []string) error {
	data, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read input: %w", err)
	}
	res, err := pipeline.PinIDs(data)
	if err != nil {
		return err
	}
	outputPath, _ := cmd.Flags().GetString("output")
	if outputPath == "" {
		_, err = os.Stdout.Write(res.Source)
		return err
	}
	if err := os.WriteFile(outputPath, res.Source, 0644); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	fmt.Fprintf(os.Stderr, "%d @id pinned, written to %s\n", res.Pinned, outputPath)
	return nil
}
