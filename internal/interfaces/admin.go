package interfaces

import (
	"context"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/constant"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/utils"
	"github.com/bitstormhub/bitstorm/pkg/middlewares/log"
	"github.com/gin-gonic/gin"
	"net/http"
)

// AddPrize 添加奖品
func (h *Handler) AddPrize(c *gin.Context) {
	rsp := HttpResponse{
		Code: constant.Success,
		Msg:  constant.GetErrMsg(constant.Success),
	}
	// HTTP响应
	req := AddPrizeReq{}
	if err := c.ShouldBind(&req); err != nil {
		log.Errorf("AddPrize|Error binding:%v", err)
		rsp.Code = constant.ErrShouldBind
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	if req.UserID <= 0 {
		log.Errorf("AddPrize|user_id invalid")
		rsp.Code = constant.ErrInputInvalid
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	ctx := context.WithValue(context.Background(), constant.ReqID, utils.NewUuid())
	err := h.adminService.AddPrize(ctx, req.Prize)
	if err != nil {
		log.Errorf("AddPrize|err:%v", err)
		rsp.Code = constant.ErrInternalServer
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	c.JSON(http.StatusOK, rsp)
}

// ImportCoupon 导入优惠券
func (h *Handler) ImportCoupon(c *gin.Context) {
	req := ImportCouponReq{}
	rsp := HttpResponse{
		Code: constant.Success,
		Msg:  constant.GetErrMsg(constant.Success),
	}
	if err := c.ShouldBind(&req); err != nil {
		log.Errorf("ImportCoupon|Error binding:%v", err)
		rsp.Code = constant.ErrShouldBind
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	if req.UserID <= 0 {
		log.Errorf("ImportCoupon|user_id invalid")
		rsp.Code = constant.ErrInputInvalid
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
		return
	}
	ctx := context.WithValue(context.Background(), constant.ReqID, utils.NewUuid())
	if err := h.adminService.ImportCoupon(ctx, req.CouponInfo.PrizeId, req.CouponInfo.Code); err != nil {
		log.Errorf("ImportCoupon|user_id invalid")
		rsp.Code = constant.ErrInputInvalid
		rsp.Msg = constant.GetErrMsg(rsp.Code)
		c.JSON(http.StatusOK, rsp)
	}
	c.JSON(http.StatusOK, rsp)
}
