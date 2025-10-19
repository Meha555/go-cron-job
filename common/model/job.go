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

// JobLog 任务执行后的日志记录
type JobLog struct {
	Name      string `json:"name" bson:"name"`
	Command   string `json:"command" bson:"command"`
	Err       string `json:"err" bson:"err"`
	Output    string `json:"output" bson:"output"`
	PlanTime  int64  `json:"plan_time" bson:"plan_time"`
	RealTime  int64  `json:"real_time" bson:"real_time"`
	StartTime int64  `json:"start_time" bson:"start_time"`
	EndTime   int64  `json:"end_time" bson:"end_time"`
}
