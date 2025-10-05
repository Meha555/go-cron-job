package model

import "encoding/json"

const kJobNamePrefix = "/cron/jobs/"

type Job struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	CronExpr string `json:"cron_expr"`
}

func (j *Job) String() string {
	jobStr, _ := json.Marshal(j)
	return string(jobStr)
}

func NewJob(name, command, cronExpr string) *Job {
	return &Job{
		Name:     kJobNamePrefix + name,
		Command:  command,
		CronExpr: cronExpr,
	}
}

func ParseJob(jobStr []byte) (job *Job, err error) {
	job = &Job{}
	if err = json.Unmarshal(jobStr, job); err != nil {
		return
	}
	return
}
