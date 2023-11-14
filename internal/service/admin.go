package service

import (
	"context"
	"fmt"
	"github.com/bitstormhub/bitstorm/lotterysvr/internal/biz"
	"github.com/bitstormhub/bitstorm/pkg/middlewares/log"
)

func (a *AdminService) AddPrize(ctx context.Context, viewPrize *biz.ViewPrize) error {
	// 因为奖品是全量string缓存，新增奖品之后缓存有变动，所有要更新
	if err := a.adminCase.AddPrize(context.Background(), viewPrize); err != nil {
		log.ErrorContextf(ctx, "adminService|AddPrize err:%v", err)
		return fmt.Errorf("adminService|AddPrize:%v", err)
	}
	return nil
}

func (a *AdminService) ImportCoupon(ctx context.Context, prizeID uint, codes string) error {
	successNum, failNum, err := a.adminCase.ImportCoupon(ctx, prizeID, codes)
	if err != nil {
		// TODO:
		return fmt.Errorf("AdminService|ImportCoupon|%v", err)
	}
	log.Infof("CouponImportHandler|successNum=%d|failNum=%d\n", successNum, failNum)
	return nil
}
