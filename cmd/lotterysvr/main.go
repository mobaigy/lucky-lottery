package main

import (
	"flag"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/conf"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/task"
	"github.com/bitstormhub/bitstorm/pkg/middlewares/discovery"
	"github.com/bitstormhub/bitstorm/pkg/middlewares/log"
	"os"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	_ "go.uber.org/automaxprocs"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string = "lottery-svr"
	// Version is the version of the compiled software.
	Version string
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")

}

func newApp(gs *grpc.Server, hs *http.Server, ts *task.TaskServer) *kratos.App {
	// new reg with etcd client
	reg := discovery.GetRegistrar()
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Server(
			gs,
			hs,
			ts,
		),
		kratos.Registrar(reg.Reg),
	)
}

func main() {
	flag.Parse()
	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	InitSource(bc.GetLog())
	app, cleanup, err := wireApp(bc.GetServer(), bc.GetData())
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}

func InitSource(c *conf.Log) {
	// 初始化日志
	log.Init(log.WithLogLevel(c.GetLevel()),
		log.WithFileName(c.GetFilename()),
		log.WithMaxSize(c.GetMaxSize()),
		log.WithMaxBackups(c.GetMaxBackups()),
		log.WithLogPath(c.GetLogPath()),
		log.WithConsole(c.GetConsole()))
}
