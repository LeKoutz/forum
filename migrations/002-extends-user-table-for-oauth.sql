BEGIN TRANSACTION;
SELECT CASE WHEN NOT EXISTS(
  SELECT 1 FROM pragma_table_info('users') WHERE name='role'
) THEN 'ALTER TABLE "users" ADD COLUMN IF NOT EXISTS "role" TEXT' ELSE 'NOOP' END;
SELECT CASE WHEN NOT EXISTS(
  SELECT 1 FROM pragma_table_info('users') WHERE name='oauth_provider'
) THEN 'ALTER TABLE "users" ADD COLUMN "oauth_provider" TEXT' ELSE 'NOOP' END;
SELECT CASE WHEN NOT EXISTS(
  SELECT 1 FROM pragma_table_info('users') WHERE name='oauth_id'
) THEN 'ALTER TABLE "users" ADD COLUMN "oauth_id" TEXT' ELSE 'NOOP' END;
END TRANSACTION;
