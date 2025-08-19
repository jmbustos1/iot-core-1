package main

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Message struct {
	IMEI           string                 `json:"imei"`
	Timestamp      time.Time              `json:"timestamp"`
	Data           map[string]interface{} `json:"data"`
	DeviceType     string                 `json:"device_type,omitempty"`
	Location       *Location              `json:"location,omitempty"`
	BatteryLevel   *int                   `json:"battery_level,omitempty"`
	SignalStrength *int                   `json:"signal_strength,omitempty"`
}

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})

	redisURL := getenv("REDIS_URL", "redis:6379")
	mongoURL := getenv("MONGODB_URL", "mongodb://iot_admin:iot_password@mongodb:27017/iot_data?authSource=admin")

	rdb := redis.NewClient(&redis.Options{Addr: redisURL}) // Ya está en formato host:port
	defer rdb.Close()

	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.WithError(err).Fatal("No se pudo conectar a Redis")
	}

	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
	if err != nil {
		log.WithError(err).Fatal("No se pudo conectar a MongoDB")
	}
	defer mongoClient.Disconnect(ctx)
	db := mongoClient.Database("iot_data")
	readings := db.Collection("device_readings")
	events := db.Collection("device_events")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)

	log.Info("Worker iniciado y escuchando cola iot_messages")

	for {
		select {
		case <-sig:
			log.Info("Cerrando worker...")
			return
		default:
			res, err := rdb.BRPop(ctx, 5*time.Second, "iot_messages").Result()
			if err == redis.Nil {
				continue
			}
			if err != nil {
				log.WithError(err).Error("Error leyendo de Redis")
				continue
			}
			if len(res) < 2 {
				continue
			}
			var msg Message
			if err := json.Unmarshal([]byte(res[1]), &msg); err != nil {
				log.WithError(err).Error("Mensaje inválido")
				continue
			}
			if msg.Timestamp.IsZero() {
				msg.Timestamp = time.Now()
			}
			// Guardar lectura
			if _, err := readings.InsertOne(ctx, msg); err != nil {
				log.WithError(err).Error("Error guardando lectura")
				continue
			}
			// Guardar evento simple de recibido
			if _, err := events.InsertOne(ctx, map[string]interface{}{
				"imei":       msg.IMEI,
				"timestamp":  msg.Timestamp,
				"event_type": "ingest",
				"message":    "Mensaje procesado por worker",
			}); err != nil {
				log.WithError(err).Error("Error guardando evento")
			}
		}
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
