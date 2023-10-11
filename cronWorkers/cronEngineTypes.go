/*
 * Copyright (c) 2023.
 */

package cronWorkers

type CronJob struct {
	Id      int
	JobId   int
	Name    string
	Trigger bool
	Store   string
	UserId  int
}
