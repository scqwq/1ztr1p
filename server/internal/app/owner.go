package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/auth"
	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/server/internal/database"
)

func runOwnerCommand(ctx context.Context, cfg config.Config, args []string) error {
	if len(args) != 2 || (args[0] != "grant" && args[0] != "transfer") || strings.TrimSpace(args[1]) == "" {
		return errors.New("usage: server owner {grant|transfer} USERNAME")
	}
	fmt.Printf("%s site ownership to %q? Type yes to confirm: ", args[0], args[1])
	answer, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	if strings.TrimSpace(answer) != "yes" {
		return errors.New("ownership change cancelled")
	}
	db, err := database.OpenPostgres(cfg.Database.PostgresDSN)
	if err != nil {
		return err
	}
	conn, err := db.DB()
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := auth.NewService(db, cfg.Auth).SetOwner(ctx, args[1], args[0] == "transfer"); err != nil {
		return err
	}
	fmt.Println("Site ownership saved.")
	return nil
}
