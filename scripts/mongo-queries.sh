#!/bin/bash

# Script para consultar MongoDB del proyecto IoT
# Uso: ./mongo-queries.sh [comando]

MONGO_CMD="docker exec iot_mongodb mongosh --username iot_admin --password iot_password --authenticationDatabase admin iot_data"

case $1 in
    "count")
        echo "📊 Total de mensajes recibidos:"
        $MONGO_CMD --eval "db.device_readings.find().count()"
        ;;
    "all")
        echo "📋 Todos los mensajes:"
        $MONGO_CMD --eval "db.device_readings.find().pretty()"
        ;;
    "events")
        echo "📝 Eventos del sistema:"
        $MONGO_CMD --eval "db.device_events.find().sort({timestamp: -1}).pretty()"
        ;;
    "devices")
        echo "📱 Dispositivos únicos:"
        $MONGO_CMD --eval "db.device_readings.distinct('imei')"
        ;;
    "stats")
        echo "📈 Estadísticas por dispositivo:"
        $MONGO_CMD --eval "db.device_readings.aggregate([{\$group: {_id: '\$imei', count: {\$sum: 1}, lastSeen: {\$max: '\$timestamp'}}}]).pretty()"
        ;;
    "recent")
        echo "🕐 Mensajes recientes (últimos 5):"
        $MONGO_CMD --eval "db.device_readings.find().sort({timestamp: -1}).limit(5).pretty()"
        ;;
    "location")
        echo "📍 Mensajes con ubicación:"
        $MONGO_CMD --eval "db.device_readings.find({location: {\$ne: null}}).pretty()"
        ;;
    "battery")
        echo "🔋 Dispositivos con batería baja (< 20%):"
        $MONGO_CMD --eval "db.device_readings.find({batterylevel: {\$lt: 20}}).pretty()"
        ;;
    *)
        echo "🔧 Comandos disponibles:"
        echo "  count     - Total de mensajes"
        echo "  all       - Todos los mensajes"
        echo "  events    - Eventos del sistema"
        echo "  devices   - Dispositivos únicos"
        echo "  stats     - Estadísticas por dispositivo"
        echo "  recent    - Mensajes recientes"
        echo "  location  - Mensajes con ubicación"
        echo "  battery   - Dispositivos con batería baja"
        echo ""
        echo "Ejemplo: ./mongo-queries.sh count"
        ;;
esac
