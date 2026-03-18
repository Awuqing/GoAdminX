package api

import (
	"fmt"
	"time"

	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
)

type PaymentAPI struct{}

func NewPaymentAPI() *PaymentAPI { return &PaymentAPI{} }

// --- 渠道管理 ---
func (a *PaymentAPI) ListChannels(c *gin.Context) {
	var channels []model.PayChannel
	global.DB.Order("id ASC").Find(&channels)
	common.Success(c, channels)
}

func (a *PaymentAPI) CreateChannel(c *gin.Context) {
	var req model.PayChannelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var count int64
	global.DB.Model(&model.PayChannel{}).Where("channel_code = ?", req.ChannelCode).Count(&count)
	if count > 0 {
		common.Fail(c, common.CodeInvalidParams, "渠道编码已存在")
		return
	}
	ch := model.PayChannel{
		ChannelCode: req.ChannelCode, ChannelName: req.ChannelName,
		AppID: req.AppID, MerchantID: req.MerchantID, SecretKey: req.SecretKey,
		NotifyURL: req.NotifyURL, Status: req.Status, Remark: req.Remark,
	}
	global.DB.Create(&ch)
	common.Success(c, ch)
}

func (a *PaymentAPI) UpdateChannel(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.PayChannelCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var ch model.PayChannel
	if err := global.DB.First(&ch, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "渠道不存在")
		return
	}
	updates := map[string]interface{}{
		"channel_name": req.ChannelName, "app_id": req.AppID,
		"merchant_id": req.MerchantID, "notify_url": req.NotifyURL,
		"status": req.Status, "remark": req.Remark,
	}
	if req.SecretKey != "" {
		updates["secret_key"] = req.SecretKey
	}
	global.DB.Model(&ch).Updates(updates)
	common.SuccessWithMessage(c, "更新成功")
}

func (a *PaymentAPI) DeleteChannel(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	global.DB.Delete(&model.PayChannel{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

// --- 订单管理 ---
func (a *PaymentAPI) ListOrders(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	channelCode := c.Query("channelCode")
	status := c.Query("status")
	keyword := c.Query("keyword")

	db := global.DB.Model(&model.PayOrder{}).Preload("Channel")
	if channelCode != "" {
		db = db.Where("channel_code = ?", channelCode)
	}
	if status != "" {
		db = db.Where("status = ?", status)
	}
	if keyword != "" {
		db = db.Where("order_no LIKE ? OR merchant_order_no LIKE ? OR subject LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	db.Count(&total)
	var orders []model.PayOrder
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&orders)
	common.SuccessWithPage(c, orders, total, page, pageSize)
}

func (a *PaymentAPI) GetOrder(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var order model.PayOrder
	if err := global.DB.Preload("Channel").First(&order, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "订单不存在")
		return
	}
	common.Success(c, order)
}

func (a *PaymentAPI) CreateOrder(c *gin.Context) {
	var req model.PayOrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	order := model.PayOrder{
		OrderNo: generateOrderNo(), MerchantOrderNo: req.MerchantOrderNo,
		ChannelCode: req.ChannelCode, Amount: req.Amount,
		Subject: req.Subject, Body: req.Body, NotifyURL: req.NotifyURL, Status: 1,
	}
	if req.ExpireMinutes > 0 {
		exp := time.Now().Add(time.Duration(req.ExpireMinutes) * time.Minute)
		order.ExpireTime = &exp
	}
	global.DB.Create(&order)
	common.Success(c, order)
}

func (a *PaymentAPI) CloseOrder(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var order model.PayOrder
	if err := global.DB.First(&order, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "订单不存在")
		return
	}
	if order.Status != 1 {
		common.Fail(c, common.CodeInvalidParams, "只有待支付订单可以关闭")
		return
	}
	global.DB.Model(&order).Update("status", 4)
	common.SuccessWithMessage(c, "订单已关闭")
}

func (a *PaymentAPI) ConfirmOrder(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var order model.PayOrder
	if err := global.DB.First(&order, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "订单不存在")
		return
	}
	if order.Status != 1 {
		common.Fail(c, common.CodeInvalidParams, "只有待支付订单可以确认")
		return
	}
	now := time.Now()
	global.DB.Model(&order).Updates(map[string]interface{}{"status": 2, "pay_time": &now})
	common.SuccessWithMessage(c, "已确认支付")
}

// --- 退款管理 ---
func (a *PaymentAPI) ListRefunds(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	db := global.DB.Model(&model.PayRefund{}).Preload("Order")
	var total int64
	db.Count(&total)
	var refunds []model.PayRefund
	db.Offset((page - 1) * pageSize).Limit(pageSize).Order("id DESC").Find(&refunds)
	common.SuccessWithPage(c, refunds, total, page, pageSize)
}

func (a *PaymentAPI) CreateRefund(c *gin.Context) {
	var req model.PayRefundCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var order model.PayOrder
	if err := global.DB.Where("order_no = ?", req.OrderNo).First(&order).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "订单不存在")
		return
	}
	if order.Status != 2 {
		common.Fail(c, common.CodeInvalidParams, "只有已支付订单可以退款")
		return
	}
	if req.RefundAmount > order.Amount {
		common.Fail(c, common.CodeInvalidParams, "退款金额不能大于订单金额")
		return
	}
	refund := model.PayRefund{
		RefundNo: "RF" + generateOrderNo(), OrderNo: req.OrderNo,
		RefundAmount: req.RefundAmount, Reason: req.Reason, Status: 1,
	}
	global.DB.Create(&refund)
	common.Success(c, refund)
}

func (a *PaymentAPI) ProcessRefund(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var body struct {
		Status int    `json:"status" binding:"oneof=2 3"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var refund model.PayRefund
	if err := global.DB.First(&refund, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "退款单不存在")
		return
	}
	if refund.Status != 1 {
		common.Fail(c, common.CodeInvalidParams, "退款单已处理")
		return
	}
	updates := map[string]interface{}{"status": body.Status, "remark": body.Remark}
	if body.Status == 2 {
		now := time.Now()
		updates["refund_time"] = &now
		global.DB.Model(&model.PayOrder{}).Where("order_no = ?", refund.OrderNo).Update("status", 3)
	}
	global.DB.Model(&refund).Updates(updates)
	common.SuccessWithMessage(c, "处理成功")
}

func (a *PaymentAPI) OrderSummary(c *gin.Context) {
	var totalOrders, paidOrders int64
	global.DB.Model(&model.PayOrder{}).Count(&totalOrders)
	global.DB.Model(&model.PayOrder{}).Where("status = 2").Count(&paidOrders)

	var amt struct{ Total int64 }
	global.DB.Model(&model.PayOrder{}).Where("status = 2").Select("COALESCE(SUM(amount),0) as total").Scan(&amt)

	var refAmt struct{ Total int64 }
	global.DB.Model(&model.PayRefund{}).Where("status = 2").Select("COALESCE(SUM(refund_amount),0) as total").Scan(&refAmt)

	common.Success(c, gin.H{
		"totalOrders": totalOrders, "paidOrders": paidOrders,
		"totalAmount": amt.Total, "refundAmount": refAmt.Total,
	})
}

func generateOrderNo() string {
	return fmt.Sprintf("%d", time.Now().UnixNano()/1000)
}
