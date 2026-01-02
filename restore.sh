#!/bin/bash

if [ -z "$1" ]; then
    echo "Uso: ./restore.sh <archivo_backup.sql>"
    echo "Backups disponibles:"
    ls -la backups/healthmonitor_backup_*.sql 2>/dev/null || echo "No hay backups disponibles"
    exit 1
fi

BACKUP_FILE=$1

if [ ! -f "$BACKUP_FILE" ]; then
    echo "Error: El archivo $BACKUP_FILE no existe"
    exit 1
fi

echo "Restaurando desde: $BACKUP_FILE"
echo "¿Estás seguro? Esto sobrescribirá todos los datos actuales. (y/N)"
read -r response

if [[ "$response" =~ ^[Yy]$ ]]; then
    # Detener la aplicación
    docker-compose stop health-monitor
    
    # Restaurar la base de datos
    docker-compose exec -T postgres psql -U monitor -d healthmonitor -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
    docker-compose exec -T postgres psql -U monitor -d healthmonitor < $BACKUP_FILE
    
    # Reiniciar la aplicación
    docker-compose start health-monitor
    
    echo "Restauración completada"
else
    echo "Restauración cancelada"
fi