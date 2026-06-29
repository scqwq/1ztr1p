//go:build ignore

package main

import (
	"fmt"
	"log"
	"os"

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

	if err := cleanupHistory(db); err != nil {
		log.Fatalf("cleanup message history: %v", err)
	}

	log.Println("message history cleanup completed successfully")
}

func cleanupHistory(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := deleteAdjacentDuplicateMessages(tx); err != nil {
			return err
		}
		if err := deleteInvalidToolCallFragments(tx); err != nil {
			return err
		}
		if err := resequenceConversationItems(tx); err != nil {
			return err
		}
		return nil
	})
}

func deleteAdjacentDuplicateMessages(tx *gorm.DB) error {
	query := `
WITH ranked AS (
    SELECT
        message_id,
        conversation_id,
        role,
        content,
        created_at,
        LAG(role) OVER (PARTITION BY conversation_id ORDER BY seq ASC, created_at ASC, message_id ASC) AS prev_role,
        LAG(content) OVER (PARTITION BY conversation_id ORDER BY seq ASC, created_at ASC, message_id ASC) AS prev_content
    FROM messages
),
duplicates AS (
    SELECT message_id
    FROM ranked
    WHERE role = 'user'
      AND role = prev_role
      AND content = prev_content
)
DELETE FROM messages AS m
USING duplicates AS d
WHERE m.message_id = d.message_id
`
	if err := tx.Exec(query).Error; err != nil {
		return fmt.Errorf("delete adjacent duplicate messages: %w", err)
	}
	return nil
}

func deleteInvalidToolCallFragments(tx *gorm.DB) error {
	query := `
WITH scored AS (
    SELECT
        tool_call_id,
        conversation_id,
        call_id,
        COALESCE(name, '') AS name,
        COALESCE(arguments, '') AS arguments,
        COALESCE(call_result, '') AS call_result,
        (
            CASE WHEN COALESCE(name, '') <> '' THEN 1 ELSE 0 END +
            CASE WHEN COALESCE(arguments, '') <> '' THEN 1 ELSE 0 END +
            CASE WHEN COALESCE(call_result, '') <> '' THEN 2 ELSE 0 END
        ) AS score,
        ROW_NUMBER() OVER (
            PARTITION BY conversation_id, call_id
            ORDER BY
                (
                    CASE WHEN COALESCE(name, '') <> '' THEN 1 ELSE 0 END +
                    CASE WHEN COALESCE(arguments, '') <> '' THEN 1 ELSE 0 END +
                    CASE WHEN COALESCE(call_result, '') <> '' THEN 2 ELSE 0 END
                ) DESC,
                seq ASC,
                created_at ASC,
                tool_call_id ASC
        ) AS rn
    FROM tool_calls
),
to_delete AS (
    SELECT tool_call_id
    FROM scored
    WHERE
        score = 0
        OR (
            COALESCE(name, '') = ''
            AND COALESCE(call_result, '') = ''
            AND length(COALESCE(arguments, '')) <= 16
        )
        OR (rn > 1 AND call_id <> '')
)
DELETE FROM tool_calls AS tc
USING to_delete AS d
WHERE tc.tool_call_id = d.tool_call_id
`
	if err := tx.Exec(query).Error; err != nil {
		return fmt.Errorf("delete invalid tool call fragments: %w", err)
	}
	return nil
}

func resequenceConversationItems(tx *gorm.DB) error {
	query := `
WITH combined AS (
    SELECT conversation_id, message_id::text AS row_id, 'message' AS row_type, seq, created_at
    FROM messages
    UNION ALL
    SELECT conversation_id, tool_call_id::text AS row_id, 'tool_call' AS row_type, seq, created_at
    FROM tool_calls
),
ordered AS (
    SELECT
        conversation_id,
        row_id,
        row_type,
        ROW_NUMBER() OVER (
            PARTITION BY conversation_id
            ORDER BY seq ASC, created_at ASC, row_type ASC, row_id ASC
        ) AS new_seq
    FROM combined
)
,
message_updates AS (
    UPDATE messages AS m
    SET seq = ordered.new_seq
    FROM ordered
    WHERE ordered.row_type = 'message'
      AND m.message_id::text = ordered.row_id
      AND m.conversation_id = ordered.conversation_id
      AND m.seq <> ordered.new_seq
    RETURNING 1
)
UPDATE tool_calls AS tc
SET seq = ordered.new_seq
FROM ordered
WHERE ordered.row_type = 'tool_call'
  AND tc.tool_call_id::text = ordered.row_id
  AND tc.conversation_id = ordered.conversation_id
  AND tc.seq <> ordered.new_seq
`
	if err := tx.Exec(query).Error; err != nil {
		return fmt.Errorf("resequence conversation items: %w", err)
	}
	return nil
}
