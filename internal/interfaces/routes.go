// routes.go

package interfaces

import (
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/service"
	engine "github.com/bitstormhub/bitstorm/pkg/middlewares/gin"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	lotteryService *service.LotteryService
	adminService   *service.AdminService
}

func NewHandler(s *service.LotteryService, a *service.AdminService) *Handler {
	return &Handler{
		lotteryService: s,
		adminService:   a,
	}
}

func NewRouter(h *Handler) *gin.Engine {
	r := engine.NewEngine(engine.WithLogger(false))

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	lotteryGroup := r.Group("lottery")
	// V1基础版获取中奖
	lotteryGroup.POST("/v1/get_lucky", h.LotteryV1)
	// 优化V2版中奖逻辑
	lotteryGroup.POST("/v2/get_lucky", h.LotteryV2)
	// 优化V3版中奖逻辑
	lotteryGroup.POST("/v3/get_lucky", h.LotteryV3)
	return r
}
