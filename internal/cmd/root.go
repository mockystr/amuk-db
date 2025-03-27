package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/internal/repository/simple_memory"
	"github.com/codecrafters-io/redis-starter-go/internal/server"
	"github.com/codecrafters-io/redis-starter-go/internal/server/config"
	"github.com/codecrafters-io/redis-starter-go/internal/server/config/memory"
	"github.com/spf13/cobra"
)

type rootParams struct {
	rdbDir     string
	dbFileName string
}

func NewRootCmd(opts ...Option) *cobra.Command {
	params := &rootParams{}

	cmd := &cobra.Command{
		Use:           "redis",
		Short:         "Redis",
		Long:          `Утилита для redis`,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// переделать setup на человеческий
			srvConfig := memory.NewConfig(
				memory.WithRDBPath(params.rdbDir),
				memory.WithDBFileName(params.dbFileName),
			)

			repo := simple_memory.NewRepo()
			srv := server.NewServer(
				server.WithRepo(repo),
				server.WithConfig(srvConfig),
			)
			srv.Run()
			return nil
		},
	}

	cmd.Flags().StringVarP(&params.rdbDir, "dir", "", config.UseDefault, "dir for storing RDB")
	cmd.Flags().StringVarP(&params.dbFileName, "dbfilename", "", config.UseDefault, "name of RDB file")

	return cmd
}
