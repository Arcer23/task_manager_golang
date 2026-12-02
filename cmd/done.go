package cmd

import(
	"fmt"
	"strconv"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use : "done [task number]",
	Short : "Mark the task as done",
	Long : "Mark a task as done by specifying its task number",
	Args : cobra.ExactArgs(1),
	Run : func(cmd *cobra.Command, args []string){
		index , err := strconv.Atoi(args[0])
		if err!= nil{
			fmt.Println("this is the invalid task number")
			return
		}
	
		tasks := loadTasks()
		if index > len(tasks){
			fmt.Println("task number is out of the range")
			return
		}

		tasks[index-1].Done = true
		saveTasks(tasks)
		fmt.Printf("Tasks %d marked as done \n", index)
	},
}