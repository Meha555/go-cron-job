package service

import (
	"context"

	"go-cron-job/common/model"
	. "go-cron-job/master/config"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type LogService struct {
	cli           *mongo.Client
	logCollection *mongo.Collection
}

func (ls *LogService) ListJobLogs(ctx context.Context, name string, skip, limit int) (jobLogs []*model.JobLog, err error) {
	jobLogs = make([]*model.JobLog, 0)
	filterByName := bson.M{"name": name}
	sortByPlanTime := bson.M{"plan_time": -1} // 按照 "plan_time" 字段进行降序排序
	var cursor *mongo.Cursor
	cursor, err = ls.logCollection.Find(ctx, filterByName, options.Find().SetSort(sortByPlanTime).SetSkip(int64(skip)).SetLimit(int64(limit)))
	if err != nil {
		return
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var jobLog model.JobLog
		if e := cursor.Decode(&jobLog); e != nil {
			logger.Errorf("decode job log failed, err: %v", e)
			continue
		}
		jobLogs = append(jobLogs, &jobLog)
	}
	// if err = cursor.All(ctx, &jobLogs); err != nil {
	// 	return
	// }
	return
}

func newLogService() *LogService {
	var cli *mongo.Client
	var err error

	cli, err = mongo.Connect(context.Background(), options.Client().ApplyURI(Cfg.MongoDb.URI), options.Client().SetConnectTimeout(Cfg.MongoDb.ConnectTimeout))
	if err != nil {
		panic(err)
	}
	logCollection := cli.Database(Cfg.MongoDb.Database).Collection(Cfg.MongoDb.Collection)
	return &LogService{
		cli:           cli,
		logCollection: logCollection,
	}
}
