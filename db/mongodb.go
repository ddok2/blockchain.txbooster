package db

import (
	"blockchain.txbooster/cmd/common"
	"blockchain.txbooster/utils"
	"context"
	"encoding/json"
	"fmt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	//"go.uber.org/zap"
	"time"
)

var (
	logger  *utils.Logger
	config  *common.Config
	mongoDB *MongoDB
)

type MongoDB struct {
	client     *mongo.Client
	collection *mongo.Collection
}

func NewMongoDB() *MongoDB {
	if mongoDB == nil {
		mongoDB = new(MongoDB)
	}

	return mongoDB
}

func (mgdb *MongoDB) Connect() bool {
	var err error

	config = common.NewConfig()
	if config == nil {
		return false
	}

	//logger = utils.NewLogger()

	uri := "mongodb://" + config.MongoDb.Ip + ":" + config.MongoDb.Port
	mgdb.client, err = mongo.NewClient(options.Client().ApplyURI(uri))
	if err != nil {
		logger.Error(err)
		return false
	}

	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	err = mgdb.client.Connect(ctx)
	if err != nil {
		logger.Info(err)
		return false
	}

	mgdb.collection = mgdb.client.Database(config.MongoDb.Database).Collection(config.MongoDb.Collection)
	if mgdb.collection == nil {
		logger.Info("Collection is nil")
		return false
	}

	return true
}

func (mgdb *MongoDB) Insert(txid string, tx string) bool {
	doc := bson.M{"txid": txid, "tx": tx}

	_, err := mgdb.collection.InsertOne(context.TODO(), doc)
	if err != nil {
		logger.Info(err)
		return false
	}

	return true
}

func (mgdb *MongoDB) Read() []string {
	ctx, _ := context.WithTimeout(context.Background(), 30*time.Second)
	cur, err := mgdb.collection.Find(context.TODO(), bson.D{})
	if err != nil {
		logger.Info(err)
		return nil
	}
	defer cur.Close(ctx)

	var temporaryBytes []byte
	var jsonDocument map[string]interface{}
	var txarr []string

	for cur.Next(ctx) {
		var result bson.M
		err := cur.Decode(&result)
		if err != nil {
			logger.Info(err)
			return nil
		}

		temporaryBytes, err = bson.MarshalExtJSON(result, true, true)

		if err != nil {
		}

		err = json.Unmarshal(temporaryBytes, &jsonDocument)
		if err != nil {
		}

		tx := jsonDocument["tx"]
		txarr = append(txarr, fmt.Sprintf("%v", tx))
		//messageQueue.SendMessage(tx)
	}

	if err := cur.Err(); err != nil {
		logger.Info(err)
		return nil
	}

	return txarr
}

func (mgdb *MongoDB) Delete(txid string) bool {
	_, err := mgdb.collection.DeleteOne(
		context.Background(),
		bson.D{
			{"txid", txid},
		},
	)
	if err != nil {
		logger.Info(err)
		return false
	}

	return true
}

func (mgdb *MongoDB) Count() (int64, error) {
	count, err := mgdb.collection.CountDocuments(context.TODO(), bson.D{}, nil)
	if err != nil {
		logger.Info(err)
		return -1, err
	}

	return count, nil
}
