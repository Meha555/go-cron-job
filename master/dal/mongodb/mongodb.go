package mongodb

import (
	"context"
	. "go-cron-job/master/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Client

func InitMongoDB() (err error) {
	DB, err = mongo.Connect(context.Background(), options.Client().ApplyURI(Cfg.MongoDb.URI), options.Client().SetConnectTimeout(Cfg.MongoDb.ConnectTimeout))
	return
}
