package cmd

import (
	"fmt"
	"strconv"
	"github.com/spf13/cobra"

)

var deleteCmd = &cobra.Command{
	Use:   "delete [task number]",
	Short: "Delete a task",
	Long:  "Delete a task by specifying its task number",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		index, err := strconv.Atoi(args[0])
		if err != nil || index < 1 {
			fmt.Println("this is the invalid task number")
			return
		}
		
	tasks := loadTasks()
	if index < len(tasks){
		fmt.Println("tasks number are in the out of the range")
		return
	}

	tasks = append(tasks[:index-1], tasks[index:]...)
	saveTasks(tasks)
	fmt.Printf("the given tasks %d have been deleted \n", index)
	},
}