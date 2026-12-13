-- Делаем колонку auto_confirm_at nullable, так как она должна быть пустой до момента настройки авто-подтверждения
ALTER TABLE fulfillment_requests ALTER COLUMN auto_confirm_at DROP NOT NULL;