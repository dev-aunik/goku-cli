package cmd

import (
	"fmt"
	"os"

	"github.com/dev-aunik/goku-cli/internal/converter"
	"github.com/spf13/cobra"
)

var (
	inputPath    string
	outputFormat string
	outputPath   string
)

var gokuCmd = &cobra.Command{
	Use:   "goku",
	Short: "Convert JSON to YAML and YAML to JSON",
	Long:  "goku converts JSON to YAML and YAML to JSON.",
	Example: `  goku -i config.json -o yaml
  goku -i config.yaml -o json
  goku -i config.json -o yaml -p output/app.yaml`,
	RunE:          runGoku,
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	if err := gokuCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func init() {
	gokuCmd.Flags().StringVarP(&inputPath, "input", "i", "", "input file path")
	gokuCmd.Flags().StringVarP(&outputFormat, "output", "o", "", "output format: json or yaml")
	gokuCmd.Flags().StringVarP(&outputPath, "path", "p", "", "custom output path with file name, example: output/app.yaml")

	_ = gokuCmd.MarkFlagRequired("input")
	_ = gokuCmd.MarkFlagRequired("output")
}

func runGoku(cmd *cobra.Command, args []string) error {
	savedPath, output, err := converter.ConvertFile(inputPath, outputFormat, outputPath)
	if err != nil {
		return err
	}

	fmt.Println(string(output))
	fmt.Fprintf(cmd.ErrOrStderr(), "Saved: %s\n", savedPath)
	return nil
}
