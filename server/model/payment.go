package model

import "time"

// PayChannel 支付渠道
type PayChannel struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ChannelCode string    `json:"channelCode" gorm:"uniqueIndex;size:32;not null;comment:渠道编码(alipay/wechat/manual)"`
	ChannelName string    `json:"channelName" gorm:"size:64;not null;comment:渠道名称"`
	AppID       string    `json:"appId" gorm:"size:128;comment:应用ID"`
	MerchantID  string    `json:"merchantId" gorm:"size:128;comment:商户号"`
	SecretKey   string    `json:"-" gorm:"size:512;comment:密钥(加密存储)"`
	NotifyURL   string    `json:"notifyUrl" gorm:"size:255;comment:异步通知地址"`
	Status      int       `json:"status" gorm:"default:1;comment:1=启用 2=禁用"`
	Remark      string    `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (PayChannel) TableName() string {
	return "pay_channels"
}

// PayOrder 支付订单
type PayOrder struct {
	ID              uint       `json:"id" gorm:"primaryKey"`
	OrderNo         string     `json:"orderNo" gorm:"uniqueIndex;size:64;not null;comment:平台订单号"`
	MerchantOrderNo string     `json:"merchantOrderNo" gorm:"size:64;index;comment:商户订单号"`
	ChannelCode     string     `json:"channelCode" gorm:"size:32;index;comment:渠道编码"`
	Channel         *PayChannel `json:"channel,omitempty" gorm:"foreignKey:ChannelCode;references:ChannelCode"`
	Amount          int64      `json:"amount" gorm:"comment:金额(分)"`
	Subject         string     `json:"subject" gorm:"size:255;comment:订单标题"`
	Body            string     `json:"body" gorm:"size:500;comment:订单描述"`
	Status          int        `json:"status" gorm:"default:1;comment:1=待支付 2=已支付 3=已退款 4=已关闭"`
	PayTime         *time.Time `json:"payTime" gorm:"comment:支付时间"`
	ExpireTime      *time.Time `json:"expireTime" gorm:"comment:过期时间"`
	NotifyURL       string     `json:"notifyUrl" gorm:"size:255;comment:通知URL"`
	ExtParams       string     `json:"extParams" gorm:"type:text;comment:扩展参数(JSON)"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
}

func (PayOrder) TableName() string {
	return "pay_orders"
}

// PayRefund 退款记录
type PayRefund struct {
	ID           uint       `json:"id" gorm:"primaryKey"`
	RefundNo     string     `json:"refundNo" gorm:"uniqueIndex;size:64;not null;comment:退款单号"`
	OrderNo      string     `json:"orderNo" gorm:"size:64;index;comment:关联订单号"`
	Order        *PayOrder  `json:"order,omitempty" gorm:"foreignKey:OrderNo;references:OrderNo"`
	RefundAmount int64      `json:"refundAmount" gorm:"comment:退款金额(分)"`
	Reason       string     `json:"reason" gorm:"size:500;comment:退款原因"`
	Status       int        `json:"status" gorm:"default:1;comment:1=处理中 2=已退款 3=已拒绝"`
	RefundTime   *time.Time `json:"refundTime" gorm:"comment:退款完成时间"`
	Remark       string     `json:"remark" gorm:"size:500;comment:备注"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

func (PayRefund) TableName() string {
	return "pay_refunds"
}

// PayChannelCreateRequest 创建支付渠道
type PayChannelCreateRequest struct {
	ChannelCode string `json:"channelCode" binding:"required,max=32"`
	ChannelName string `json:"channelName" binding:"required,max=64"`
	AppID       string `json:"appId"`
	MerchantID  string `json:"merchantId"`
	SecretKey   string `json:"secretKey"`
	NotifyURL   string `json:"notifyUrl"`
	Status      int    `json:"status" binding:"oneof=1 2"`
	Remark      string `json:"remark" binding:"max=500"`
}

// PayOrderCreateRequest 创建订单
type PayOrderCreateRequest struct {
	MerchantOrderNo string `json:"merchantOrderNo" binding:"required,max=64"`
	ChannelCode     string `json:"channelCode" binding:"required,max=32"`
	Amount          int64  `json:"amount" binding:"required,gt=0"`
	Subject         string `json:"subject" binding:"required,max=255"`
	Body            string `json:"body" binding:"max=500"`
	NotifyURL       string `json:"notifyUrl"`
	ExpireMinutes   int    `json:"expireMinutes"`
}

// PayRefundCreateRequest 创建退款
type PayRefundCreateRequest struct {
	OrderNo      string `json:"orderNo" binding:"required"`
	RefundAmount int64  `json:"refundAmount" binding:"required,gt=0"`
	Reason       string `json:"reason" binding:"required,max=500"`
}
