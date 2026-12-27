package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"hydectl/internal/hydeshell"
	"hydectl/internal/logger"
	"hydectl/internal/theme"

	"github.com/adrg/xdg"
	"github.com/spf13/cobra"
)

var (
	skipClone    bool
	fetchTheme   string
	selectTheme  bool
	listThemes   bool
	jsonOutput   bool
	previewTheme string
	previewText  string
	themeName    string
	themeURL     string
	removeYes    bool
	removeDryRun bool
	removePurge  bool
)

// themeCmd represents the base command for theme operations
var themeCmd = &cobra.Command{
	Use:   "theme",
	Short: "Manage themes",
	Long:  `Manage themes including selecting, navigating, importing, and listing available themes.`,
}

// themeSelectCmd represents the "theme select" command
var themeSelectCmd = &cobra.Command{
	Use:   "select",
	Short: "Select a theme",
	Run: func(cmd *cobra.Command, args []string) {
		hydeshell.RunCommand("theme.select")
	},
}

// themeNextCmd represents the "theme next" command
var themeNextCmd = &cobra.Command{
	Use:   "next",
	Short: "Switch to the next theme",
	Run: func(cmd *cobra.Command, args []string) {
		hydeshell.RunCommand("theme.switch", "-n")
	},
}

// themePrevCmd represents the "theme prev" command
var themePrevCmd = &cobra.Command{
	Use:   "prev",
	Short: "Switch to the previous theme",
	Run: func(cmd *cobra.Command, args []string) {
		hydeshell.RunCommand("theme.switch", "-p")
	},
}

// themeSetCmd represents the "theme set" command
var themeSetCmd = &cobra.Command{
	Use:   "set [theme name]",
	Short: "Set a theme using the specified theme name",
	Long:  "Set a theme using the specified theme name.",
	Args:  cobra.ExactArgs(1), // Ensure exactly one argument is provided
	Run: func(cmd *cobra.Command, args []string) {
		themeName := args[0]
		hydeshell.RunCommand("theme.switch", "-s", themeName)
	},
}

// themeImportCmd represents the "theme import" command
var themeImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Import themes",
	Long:  `Imports themes from the hyde-gallery repository or a specific theme by name and URL.`,
	Run: func(cmd *cobra.Command, args []string) {
		if themeName != "" && themeURL != "" {
			fmt.Printf("Importing theme: %s from URL: %s\n", themeName, themeURL)
			hydeshell.RunCommand("theme.patch", themeName, themeURL)
			return
		}

		if jsonOutput {
			fmt.Println("Fetching JSON data after cloning.")
			hydeshell.RunCommand("theme.import", "--json")
		}
		if previewTheme != "" {
			hydeshell.RunCommand("theme.import", "--preview", previewTheme)
		}
		if previewText != "" {
			hydeshell.RunCommand("theme.import", "--preview-text", previewText)
		}
		if skipClone {
			fmt.Println("Importing themes with --skip-clone.")
			hydeshell.RunCommand("theme.import", "--skip-clone")
		}
		if fetchTheme != "" {
			hydeshell.RunCommand("theme.import", "--fetch", fetchTheme)
		}
		if selectTheme {
			hydeshell.RunCommand("theme.import", "--select")
		}
		if listThemes {
			hydeshell.RunCommand("theme.import", "--list")
		}
		if !jsonOutput && previewTheme == "" && previewText == "" && !skipClone && fetchTheme == "" && !selectTheme && !listThemes {
			hydeshell.RunCommand("theme.import", "--select")
		}
	},
}

// themeRemoveCmd represents the "theme remove" command
var themeRemoveCmd = &cobra.Command{
	Use:   "remove [theme name]",
	Short: "Remove an installed theme",
	Long: `Permanently delete an installed theme. The active theme cannot be removed.
A theme listed in HyDE's themepatcher.lst comes back when HyDE restores its themes.`,
	Args: cobra.ExactArgs(1), // Ensure exactly one argument is provided
	Run: func(cmd *cobra.Command, args []string) {
		plan, err := theme.NewPlan(theme.Paths{
			Home:       xdg.Home,
			ConfigHome: xdg.ConfigHome,
			DataHome:   xdg.DataHome,
			StateHome:  xdg.StateHome,
		}, args[0], removePurge)
		if err != nil {
			logger.Errorf("Error removing theme: %v", err)
			fmt.Printf("Error removing theme: %v\n", err)
			return
		}

		fmt.Printf("Delete permanently:\n  %s\n", plan.Dir)
		for _, asset := range plan.Assets {
			fmt.Printf("  %s\n", asset)
		}
		if len(plan.Kept) > 0 {
			fmt.Println("Keep:")
			for _, kept := range plan.Kept {
				fmt.Printf("  %s (%s)\n", kept.Path, kept.Reason)
			}
		}
		if removeDryRun {
			return
		}

		if !removeYes {
			fmt.Print("This cannot be undone. Continue? [y/N] ")
			// A closed stdin reads as an empty answer, which means no
			answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			answer = strings.ToLower(strings.TrimSpace(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Cancelled, nothing was removed.")
				return
			}
		}

		if err := plan.Apply(); err != nil {
			logger.Errorf("Error removing theme: %v", err)
			fmt.Printf("Error removing theme: %v\n", err)
			return
		}
		fmt.Printf("Removed theme: %s\n", plan.Theme)
	},
}

func init() {
	// Add subcommands to themeCmd
	themeCmd.AddCommand(themeSelectCmd)
	themeCmd.AddCommand(themeNextCmd)
	themeCmd.AddCommand(themePrevCmd)
	themeCmd.AddCommand(themeSetCmd)

	// Add flags to themeImportCmd
	themeImportCmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "Fetch JSON data after cloning")
	themeImportCmd.Flags().BoolVar(&skipClone, "skip-clone", false, "Skip cloning repository")
	themeImportCmd.Flags().StringVarP(&fetchTheme, "fetch", "f", "", "Fetch and update a specific theme by name ('all' to fetch all themes)")
	themeImportCmd.Flags().StringVar(&themeName, "name", "", "Name of the theme to import")
	themeImportCmd.Flags().StringVar(&themeURL, "url", "", "URL of the theme to import. Accepts a URL or a path to a local theme")
	themeImportCmd.MarkFlagsRequiredTogether("name", "url")

	// Add flags to themeRemoveCmd
	themeRemoveCmd.Flags().BoolVarP(&removeYes, "yes", "y", false, "Do not ask for confirmation")
	themeRemoveCmd.Flags().BoolVar(&removeDryRun, "dry-run", false, "Show what would be removed and exit")
	themeRemoveCmd.Flags().BoolVar(&removePurge, "purge", false, "Also remove GTK, icon and cursor themes that nothing else uses")

	themeCmd.AddCommand(themeImportCmd)
	themeCmd.AddCommand(themeRemoveCmd)
	rootCmd.AddCommand(themeCmd)
}
