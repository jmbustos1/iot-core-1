package main

import (
	"bufio"
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

func main() {
	log := logrus.New()
	log.Info("TCP Server iniciado")

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: getenv("REDIS_URL", "redis:6379"),
	})
	defer redisClient.Close()

	// Verificar Redis
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Fatal("Error Redis:", err)
	}

	// TCP Server
	listener, err := net.Listen("tcp", ":"+getenv("TCP_PORT", "8080"))
	if err != nil {
		log.Fatal("Error TCP:", err)
	}
	defer listener.Close()

	// Señales
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Aceptar conexiones
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				continue
			}
			go handleConn(conn, redisClient)
		}
	}()

	<-sigChan
	log.Info("Cerrando...")
}

func handleConn(conn net.Conn, redisClient *redis.Client) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		if message == "" {
			continue
		}

		// Solo empujar a Redis
		redisClient.LPush(context.Background(), "iot_messages", message)
	}
}

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
