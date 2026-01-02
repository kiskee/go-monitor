#!/bin/bash

# Crear directorio de backups si no existe
mkdir -p backups

# Generar nombre de archivo con timestamp
BACKUP_FILE="backups/healthmonitor_backup_$(date +%Y%m%d_%H%M%S).sql"

# Crear backup
docker-compose exec -T postgres pg_dump -U monitor -d healthmonitor > $BACKUP_FILE

echo "Backup creado: $BACKUP_FILE"

# Mantener solo los últimos 7 backups
ls -t backups/healthmonitor_backup_*.sql | tail -n +8 | xargs -r rm

echo "Backups antiguos eliminados, manteniendo los últimos 7"