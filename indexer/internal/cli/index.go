package cli

import (
	"fmt"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Index the specified Git repository into the database",
	Long: `The 'index' command processes a Git repository and stores its complete history
into GitStory’s local database. This includes commits, metadata, file changes,
diff excerpts, authorship information, and structural evolution over time.

Indexing is the foundation for all higher-level GitStory features such as:
  • semantic commit analysis
  • time-bounded repository summaries
  • historical evolution queries
  • activity heatmaps and timeline intelligence
  • chunk-based retrieval for LLM summarization

Without indexing, the GitStory engine cannot perform retrieval or generate
summaries.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("indexing logs:")
		repo, err := git.PlainOpen(args[0])
		if err != nil {
			panic("Failed to open Repository!")
		}
		// ... retrieves the commit history
		since := time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)
		until := time.Date(2019, 7, 30, 0, 0, 0, 0, time.UTC)
		commitIter, err := repo.Log(&git.LogOptions{Since: &since, Until: &until})
		if err != nil {
			panic("Failed to log the Repository!")
		}
		// ... just iterates over the commits, printing it
		err = commitIter.ForEach(func(c *object.Commit) error {
			fmt.Println(c)

			return nil
		})
		if err != nil {
			panic("Failed to iterate commits of a certain Logs!")
		}
	},
}

func init() {
	rootCmd.AddCommand(indexCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// indexCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// indexCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
