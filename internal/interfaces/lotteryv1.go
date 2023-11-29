package interfaces

import (
	"context"
	pb "github.com/bitstormhub/bitstorm/lotterysvr/api/lottery/v1"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/constant"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/utils"
	"github.com/bitstormhub/bitstorm/pkg/middlewares/log"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (h *Handler) LotteryV1(c *gin.Context) {
	rsp := HttpResponse{}
	// HTTP响应
	req := LotteryReq{}
	if err := c.ShouldBind(&req); err != nil {
		log.Errorf("LotteryV1|Error binding:%v", err)
		rsp.Code = constant.ErrShouldBind
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	//log.Infof("LotteryV1|Handler|req=====%+v", req)
	h.lotteryV1(&req, &rsp)
	c.JSON(http.StatusOK, rsp)
}

func (h *Handler) lotteryV1(lotteryReq *LotteryReq, lotteryRsp *HttpResponse) {
	ctx := context.WithValue(context.Background(), constant.ReqID, utils.NewUuid())
	req := &pb.LotteryReq{
		UserId:   uint32(lotteryReq.UserID),
		UserName: lotteryReq.UserName,
		Ip:       lotteryReq.IP,
	}
	// 2. 验证用户今日抽奖次数
	rsp, err := h.lotteryService.LotteryV1(ctx, req)
	if err != nil {
		log.ErrorContextf(ctx, "http lotteryv1|err:%v", err)
		return
	}
	lotteryRsp.Code = constant.ErrCode(rsp.CommonRsp.Code)
	lotteryRsp.Msg = rsp.CommonRsp.Msg
	lotteryRsp.Data = rsp.PrizeInfo
}
