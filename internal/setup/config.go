package setup

import (
	"flag"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/replication"
	"github.com/samber/lo"
)

var (
	portFlag = flag.Int("port", 0, "Port")

	rdbDir      = flag.String("dir", "", "RDB directory")
	rdbFileName = flag.String("dbfilename", "", "RDB file name")

	replicaOf = flag.String("replicaof", "", `master's url to connect in format: "<MASTER_HOST> <MASTER_PORT>"`)
)

type ServerConfig struct {
	Port int
}
type RDBConfig struct {
	Dir      string
	FileName string
}
type ReplicationConfig struct {
	Role       replication.Role
	InitialID  string
	MasterHost string
	MasterPort int
}

type Config struct {
	Server      ServerConfig
	RDB         RDBConfig
	Replication ReplicationConfig
}

func NewConfig() *Config {
	flag.Parse()

	serverConfig := ServerConfig{
		Port: lo.CoalesceOrEmpty(*portFlag, 6379),
	}

	replicationConfig := ReplicationConfig{
		Role:       replication.Master,
		InitialID:  lo.Must(generateSHA(40)),
		MasterHost: "127.0.0.1",
		MasterPort: serverConfig.Port,
	}
	if *replicaOf != "" {
		// instance is replica
		parts := strings.Split(*replicaOf, " ")
		if len(parts) != 2 {
			panic("invalid replicaof flag format")
		}

		replicationConfig.Role = replication.Slave
		replicationConfig.MasterHost = parts[0]
		replicationConfig.MasterPort = lo.Must(strconv.Atoi(parts[1]))
		//replicationConfig.InitialID = replication.UnknownReplicaID
	}

	return &Config{
		Server: serverConfig,
		RDB: RDBConfig{
			Dir:      lo.CoalesceOrEmpty(*rdbDir, "local/"),
			FileName: lo.CoalesceOrEmpty(*rdbFileName, "dump.rdb"),
		},
		Replication: replicationConfig,
	}
}
