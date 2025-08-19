package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
)

// Message representa un mensaje IoT
type Message struct {
	IMEI           string                 `json:"imei"`
	Timestamp      time.Time              `json:"timestamp"`
	Data           map[string]interface{} `json:"data"`
	DeviceType     string                 `json:"device_type,omitempty"`
	BatteryLevel   *int                   `json:"battery_level,omitempty"`
	SignalStrength *int                   `json:"signal_strength,omitempty"`
}

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{})
	log.Info("Iniciando servidor TCP IoT simplificado")

	// Conectar a Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     getenv("REDIS_URL", "redis:6379"),
		Password: "",
		DB:       0,
	})
	defer redisClient.Close()

	// Verificar conexión a Redis
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.WithError(err).Fatal("Error conectando a Redis")
	}
	log.Info("Conectado a Redis")

	// Configurar servidor TCP
	tcpPort := getenv("TCP_PORT", "8080")
	listener, err := net.Listen("tcp", ":"+tcpPort)
	if err != nil {
		log.WithError(err).Fatal("Error iniciando servidor TCP")
	}
	defer listener.Close()

	log.WithField("port", tcpPort).Info("Servidor TCP iniciado")

	// Canal para señales de terminación
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Bucle principal
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				log.WithError(err).Error("Error aceptando conexión")
				continue
			}
			go handleConnection(conn, redisClient, log)
		}
	}()

	// Esperar señal de terminación
	<-sigChan
	log.Info("Cerrando servidor...")
}

func handleConnection(conn net.Conn, redisClient *redis.Client, log *logrus.Logger) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	log.WithField("remote_addr", remoteAddr).Info("Nueva conexión")

	conn.SetReadDeadline(time.Now().Add(30 * time.Second))

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Procesar mensaje
		if err := processMessage(line, redisClient, log); err != nil {
			log.WithError(err).Error("Error procesando mensaje")
			sendErrorResponse(conn, err.Error())
			continue
		}

		sendSuccessResponse(conn)
	}

	if err := scanner.Err(); err != nil {
		log.WithError(err).Error("Error leyendo conexión")
	}

	log.WithField("remote_addr", remoteAddr).Info("Conexión cerrada")
}

func processMessage(messageStr string, redisClient *redis.Client, log *logrus.Logger) error {
	// Parsear JSON
	var message Message
	if err := json.Unmarshal([]byte(messageStr), &message); err != nil {
		return fmt.Errorf("error parseando JSON: %w", err)
	}

	// Validar IMEI
	if message.IMEI == "" {
		return fmt.Errorf("IMEI requerido")
	}

	// Establecer timestamp si no está presente
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// Encolar en Redis
	messageJSON, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("error serializando mensaje: %w", err)
	}

	ctx := context.Background()
	err = redisClient.LPush(ctx, "iot_messages", messageJSON).Err()
	if err != nil {
		return fmt.Errorf("error encolando mensaje: %w", err)
	}

	log.WithFields(logrus.Fields{
		"imei": message.IMEI,
		"data": message.Data,
	}).Info("Mensaje encolado exitosamente")

	return nil
}

func sendSuccessResponse(conn net.Conn) {
	response := map[string]interface{}{
		"status":    "success",
		"message":   "Mensaje procesado correctamente",
		"timestamp": time.Now().Unix(),
	}

	responseJSON, _ := json.Marshal(response)
	responseStr := string(responseJSON) + "\n"
	conn.Write([]byte(responseStr))
}

func sendErrorResponse(conn net.Conn, errorMsg string) {
	response := map[string]interface{}{
		"status":    "error",
		"message":   errorMsg,
		"timestamp": time.Now().Unix(),
	}

	responseJSON, _ := json.Marshal(response)
	responseStr := string(responseJSON) + "\n"
	conn.Write([]byte(responseStr))
}

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
