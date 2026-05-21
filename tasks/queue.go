package tasks

import (
	"go-email-service/utils"
)

type EmailTask struct{
	To string
	Code string
}

var emailQueue=make(chan EmailTask,100)

func EnqueueEmail(to,code string){
	emailQueue <- EmailTask{To:to,Code:code}
}

func StartEmailWorker() {
	go func(){
		for task := range emailQueue{
			utils.SendEmail(task.To,task.Code)
		}
	}()
}