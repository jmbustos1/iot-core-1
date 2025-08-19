package main

import (
	"context"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	log := logrus.New()
	log.Info("Worker iniciado")

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: getenv("REDIS_URL", "redis:6379"),
	})
	defer redisClient.Close()

	// MongoDB
	mongoClient, err := mongo.Connect(context.Background(),
		options.Client().ApplyURI(getenv("MONGODB_URL", "mongodb://iot_admin:iot_password@mongodb:27017/iot_data?authSource=admin")))
	if err != nil {
		log.Fatal("Error MongoDB:", err)
	}
	defer mongoClient.Disconnect(context.Background())

	// Colección
	collection := mongoClient.Database("iot_data").Collection("device_readings")

	// Bucle principal
	for {
		// Tomar mensaje de Redis
		result, err := redisClient.BRPop(context.Background(), 5*time.Second, "iot_messages").Result()
		if err != nil {
			continue
		}

		if len(result) < 2 {
			continue
		}

		// Guardar en MongoDB (sin parsear, guardar como string)
		_, err = collection.InsertOne(context.Background(), map[string]interface{}{
			"message":   result[1],
			"timestamp": time.Now(),
		})
		if err != nil {
			log.Error("Error guardando:", err)
		}
	}
}

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
