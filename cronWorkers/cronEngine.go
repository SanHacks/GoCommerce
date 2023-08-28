/*
 * Copyright (c) 2023.
 */

package cronWorkers

import (
	"database/sql"
	"log"
)

// Manage cron , so what this function is going to do is that it will keep running using
// Sleep timer, any function that is passed to it will be executed after the sleep timer
// Get Job From DB Table CronJobs
// Get List Of Functions That Are Supported
// Make it possible to install these jobs ,
// meaning with each install the function will get registered to the cron table so to make sure
// it is run mainly
// id, job_id, name, trigger, store, user_id
func main() {
	//Sleep Timer run every 10 seconds 	or so
	//Get Job From DB Table CronJobs
	//Get List Of Functions That Are Supported
	//Make it possible to install these jobs ,
	//meaning with each install the function will get registered to the cron table so to make sure
	//it is run mainly
	//id, job_id, name, trigger, store, user_id

}

type CronJob struct {
	Id      int
	JobId   int
	Name    string
	Trigger bool
	Store   string
	UserId  int
}

func runCron() {

	//Select from db where trigger is true
	db := dbConnection()
	//Get all cron jobs
	cronJobs, err := db.Query(`SELECT * FROM cron_jobs WHERE trigger = ?`, true)
	if err != nil {
		log.Println(err.Error())
	}
	//Loop through cron jobs
	for cronJobs.Next() {
		var cronJob CronJob
		cronJobs.Scan(&cronJob.Id, &cronJob.JobId, &cronJob.Name, &cronJob.Trigger, &cronJob.Store, &cronJob.UserId)

	}
}

func dbConnection() *sql.DB {
	db, err := sql.Open("mysql", "root:gundo@tcp(goweb:3306)/goweb")
	if err != nil {
		log.Println(err.Error())
	}
	return db
}
