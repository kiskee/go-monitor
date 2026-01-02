@echo off
if not exist backups mkdir backups

set BACKUP_FILE=backups\healthmonitor_backup_%date:~-4,4%%date:~-10,2%%date:~-7,2%_%time:~0,2%%time:~3,2%%time:~6,2%.sql
set BACKUP_FILE=%BACKUP_FILE: =0%

docker-compose exec -T postgres pg_dump -U monitor -d healthmonitor > %BACKUP_FILE%

echo Backup creado: %BACKUP_FILE%

REM Mantener solo los ultimos 7 backups
for /f "skip=7 delims=" %%i in ('dir /b /o-d backups\healthmonitor_backup_*.sql 2^>nul') do del "backups\%%i"

echo Backups antiguos eliminados