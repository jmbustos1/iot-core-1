#!/bin/bash

# Script para cambiar a versiones ultra-minimales
echo "🔄 Cambiando a versiones ultra-minimales..."

# Detener servicios actuales
echo "⏹️  Deteniendo servicios actuales..."
docker compose down

# Cambiar al docker-compose ultra-minimal
echo "📝 Cambiando a docker-compose ultra-minimal..."
cp docker-compose-ultra-minimal.yml docker-compose.yml

# Levantar servicios ultra-minimales
echo "🚀 Levantando servicios ultra-minimales..."
docker compose up -d

echo "✅ Cambio completado!"
echo "📊 Para verificar: docker compose ps"
echo "🧪 Para probar: echo '{\"imei\":\"123\",\"data\":{\"temp\":25}}' | nc localhost 8080"
