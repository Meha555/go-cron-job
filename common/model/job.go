package model

import (
	"encoding/json"
	"strings"
)

type Job struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	CronExpr string `json:"cron_expr"`
}

func (j *Job) String() string {
	jobStr, _ := json.Marshal(j)
	return string(jobStr)
}

func ParseJob(jobStr []byte) (job *Job, err error) {
	job = &Job{}
	if err = json.Unmarshal(jobStr, job); err != nil {
		return
	}
	return
}

func ExtractJobName(jobStr []byte, dirPrefix string) string {
	return strings.TrimPrefix(string(jobStr), dirPrefix)
}
