// 领域错误定义
// 领域层的错误是业务语义级别的，不涉及 HTTP 状态码
package domain

import "errors"

// ========== 用户领域错误 ==========
var (
	ErrInvalidUsername       = errors.New("用户名长度为3-20个字符")
	ErrInvalidPassword       = errors.New("密码长度为6-20个字符")
	ErrPasswordEncryptFailed = errors.New("密码加密失败")
	ErrUserAlreadyExists     = errors.New("用户名已存在")
	ErrUserNotFound          = errors.New("用户不存在")
	ErrWrongPassword         = errors.New("用户名或密码错误")
)

// ========== 商品领域错误 ==========
var (
	ErrInvalidGoodTitle = errors.New("商品标题长度为1-100个字符")
	ErrInvalidGoodPrice = errors.New("商品价格须在0.01-999999之间")
	ErrGoodNotFound     = errors.New("商品不存在")
	ErrGoodNotOnSale    = errors.New("商品不在售，无法购买")
	ErrGoodNotSold      = errors.New("商品非售出状态，无法恢复在售")
	ErrGoodNotOwned     = errors.New("只能操作自己发布的商品")
)

// ========== 订单领域错误 ==========
var (
	ErrOrderNotFound      = errors.New("订单不存在")
	ErrOrderCannotConfirm = errors.New("只能确认待确认状态的订单")
	ErrOrderCannotCancel  = errors.New("只能取消待确认状态的订单")
	ErrOrderNotOwned      = errors.New("只能操作自己的订单")
	ErrCannotBuyOwnGood   = errors.New("不能购买自己发布的商品")
)
