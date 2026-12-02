package cmd

import(
	"github.com/spf13/cobra"
)

var rootCmd =&cobra.Command{
	Use : "taskmanager",
	Short : "Task Manager CLI Application ",
	Long : "Task manager is a simple cli apaplication supporting my daily life uses",
}

func Execute(){
	cobra.CheckErr(rootCmd.Execute())
}

func init(){
	rootCmd.AddCommand(addCmd)
	rootCmd.Addcommand(listCmd)
	rootCmd.AddCommand(doneCmd)
	rootCmd.AddCommand(deteleCmd)
}