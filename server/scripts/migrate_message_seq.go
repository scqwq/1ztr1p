//go:build ignore

package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load("../.env")
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		log.Fatal("POSTGRES_DSN is required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}

	if err := migrateMessageSeq(db); err != nil {
		log.Fatalf("migrate message seq: %v", err)
	}

	log.Println("message seq migration completed successfully")
}

func migrateMessageSeq(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		hasMessages := tx.Migrator().HasTable(&model.Message{})
		if !hasMessages {
			return errors.New("messages table does not exist")
		}

		if tx.Migrator().HasColumn(&model.Message{}, "req") && !tx.Migrator().HasColumn(&model.Message{}, "seq") {
			if err := tx.Exec(`ALTER TABLE messages RENAME COLUMN req TO seq`).Error; err != nil {
				return fmt.Errorf("rename messages.req to seq: %w", err)
			}
		}

		if !tx.Migrator().HasColumn(&model.Message{}, "seq") {
			if err := tx.Exec(`ALTER TABLE messages ADD COLUMN seq BIGINT`).Error; err != nil {
				return fmt.Errorf("add messages.seq column: %w", err)
			}
		}

		hasToolCalls := tx.Migrator().HasTable(&model.ToolCall{})
		if hasToolCalls && tx.Migrator().HasColumn(&model.ToolCall{}, "req") && !tx.Migrator().HasColumn(&model.ToolCall{}, "seq") {
			if err := tx.Exec(`ALTER TABLE tool_calls RENAME COLUMN req TO seq`).Error; err != nil {
				return fmt.Errorf("rename tool_calls.req to seq: %w", err)
			}
		}

		if err := fillMessageSeq(tx); err != nil {
			return err
		}

		if err := tx.Exec(`ALTER TABLE messages ALTER COLUMN seq SET NOT NULL`).Error; err != nil {
			return fmt.Errorf("set messages.seq not null: %w", err)
		}

		if err := tx.Exec(`DROP INDEX IF EXISTS idx_conversation_req`).Error; err != nil {
			return fmt.Errorf("drop old messages req index: %w", err)
		}
		if err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_conversation_seq ON messages (conversation_id, seq ASC)`).Error; err != nil {
			return fmt.Errorf("create messages seq index: %w", err)
		}

		if err := tx.AutoMigrate(&model.ToolCall{}); err != nil {
			return fmt.Errorf("migrate tool_calls table: %w", err)
		}
		if err := tx.Exec(`DROP INDEX IF EXISTS idx_tool_call_req`).Error; err != nil {
			return fmt.Errorf("drop old tool_calls req index: %w", err)
		}
		if err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_tool_call_seq ON tool_calls (conversation_id, seq ASC)`).Error; err != nil {
			return fmt.Errorf("create tool_calls seq index: %w", err)
		}

		return nil
	})
}

func fillMessageSeq(tx *gorm.DB) error {
	type messageSeqRow struct {
		MessageID string
		Seq       int64
	}

	rows := make([]messageSeqRow, 0)
	query := `
WITH ordered AS (
    SELECT
        message_id,
        ROW_NUMBER() OVER (
            PARTITION BY conversation_id
            ORDER BY created_at ASC, message_id ASC
        ) AS seq
    FROM messages
)
SELECT message_id::text AS message_id, seq
FROM ordered
`
	if err := tx.Raw(query).Scan(&rows).Error; err != nil {
		return fmt.Errorf("query message seq order: %w", err)
	}

	for _, row := range rows {
		if err := tx.Exec(`UPDATE messages SET seq = ? WHERE message_id::text = ? AND (seq IS NULL OR seq <> ?)`, row.Seq, row.MessageID, row.Seq).Error; err != nil {
			return fmt.Errorf("update message %s seq: %w", row.MessageID, err)
		}
	}

	return nil
}
