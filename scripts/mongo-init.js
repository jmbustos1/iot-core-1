// Script de inicialización para MongoDB
// Base de datos para datos no relacionales del sistema IoT

// Crear base de datos
db = db.getSiblingDB('iot_data');

// Crear usuario para la aplicación
db.createUser({
    user: 'iot_app',
    pwd: 'iot_app_password',
    roles: [
        {
            role: 'readWrite',
            db: 'iot_data'
        }
    ]
});

// Crear colecciones con validación de esquemas
db.createCollection('device_readings', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['imei', 'timestamp', 'data'],
            properties: {
                imei: {
                    bsonType: 'string',
                    description: 'IMEI del dispositivo - requerido'
                },
                timestamp: {
                    bsonType: 'date',
                    description: 'Timestamp de la lectura - requerido'
                },
                data: {
                    bsonType: 'object',
                    description: 'Datos de la lectura - requerido'
                },
                device_type: {
                    bsonType: 'string',
                    description: 'Tipo de dispositivo'
                },
                location: {
                    bsonType: 'object',
                    properties: {
                        latitude: { bsonType: 'double' },
                        longitude: { bsonType: 'double' }
                    }
                },
                battery_level: {
                    bsonType: 'int',
                    minimum: 0,
                    maximum: 100
                },
                signal_strength: {
                    bsonType: 'int',
                    minimum: -120,
                    maximum: 0
                }
            }
        }
    }
});

db.createCollection('device_events', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['imei', 'timestamp', 'event_type'],
            properties: {
                imei: {
                    bsonType: 'string',
                    description: 'IMEI del dispositivo - requerido'
                },
                timestamp: {
                    bsonType: 'date',
                    description: 'Timestamp del evento - requerido'
                },
                event_type: {
                    bsonType: 'string',
                    enum: ['connection', 'disconnection', 'error', 'warning', 'info'],
                    description: 'Tipo de evento - requerido'
                },
                message: {
                    bsonType: 'string',
                    description: 'Mensaje del evento'
                },
                metadata: {
                    bsonType: 'object',
                    description: 'Metadatos adicionales del evento'
                }
            }
        }
    }
});

db.createCollection('device_configs', {
    validator: {
        $jsonSchema: {
            bsonType: 'object',
            required: ['imei', 'config_key', 'config_value'],
            properties: {
                imei: {
                    bsonType: 'string',
                    description: 'IMEI del dispositivo - requerido'
                },
                config_key: {
                    bsonType: 'string',
                    description: 'Clave de configuración - requerido'
                },
                config_value: {
                    bsonType: ['string', 'number', 'boolean', 'object'],
                    description: 'Valor de configuración - requerido'
                },
                updated_at: {
                    bsonType: 'date',
                    description: 'Timestamp de última actualización'
                }
            }
        }
    }
});

// Crear índices para optimizar consultas
db.device_readings.createIndex({ "imei": 1, "timestamp": -1 });
db.device_readings.createIndex({ "timestamp": -1 });
db.device_readings.createIndex({ "device_type": 1 });

db.device_events.createIndex({ "imei": 1, "timestamp": -1 });
db.device_events.createIndex({ "event_type": 1, "timestamp": -1 });
db.device_events.createIndex({ "timestamp": -1 });

db.device_configs.createIndex({ "imei": 1, "config_key": 1 }, { unique: true });

// Crear índices TTL para limpiar datos antiguos (opcional)
// db.device_readings.createIndex({ "timestamp": 1 }, { expireAfterSeconds: 7776000 }); // 90 días
// db.device_events.createIndex({ "timestamp": 1 }, { expireAfterSeconds: 2592000 }); // 30 días

print('MongoDB inicializado correctamente');
