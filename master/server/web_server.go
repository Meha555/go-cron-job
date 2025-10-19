package server

import (
	. "go-cron-job/master/config"
	v1 "go-cron-job/master/server/api/v1"
	"net/http"
	"time"

	"github.com/Meha555/go-tinylog"
	"github.com/gin-gonic/gin"

	// for swagger

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// WebServer 暴露HTTP接口给Web控制台
type WebServer struct {
	httpServer *http.Server
	engine     *gin.Engine
}

func NewServer(addr string, port string, readTimeout, writeTimeout time.Duration) *WebServer {
	s := &WebServer{
		httpServer: &http.Server{
			Addr: addr + ":" + port,
			// mux实际上也是一个http.Handler，只是帮我们转发一下，所以叫做mutiplexer
			Handler:      nil,
			ReadTimeout:  readTimeout,
			WriteTimeout: writeTimeout,
		},
	}
	s.registerRouter()
	return s
}

func (s *WebServer) ListenAndServe() error {
	logger.Infof("http server listen at %s ...", s.httpServer.Addr)
	return s.engine.Run(s.httpServer.Addr)
}

func (s *WebServer) Close() error {
	return s.httpServer.Close()
}

func (s *WebServer) registerRouter() {
	s.engine = gin.Default()
	s.httpServer.Handler = s.engine

	// swagger 文档
	s.engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 静态文件服务
	s.engine.Static("/static", Cfg.WebServer.Webroot)
	s.engine.LoadHTMLGlob(Cfg.WebServer.Webroot + "/*")

	// 根路径返回index.html
	s.engine.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	apiGroup := s.engine.Group("/api/v1")
	{
		new(v1.JobController).RegisterRouter(apiGroup)
		new(v1.WorkerController).RegisterRouter(apiGroup)
		new(v1.HealthController).RegisterRouter(apiGroup)
	}
}

var logger *tinylog.Logger

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "http server", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}
