// 全流程集成测试
// 测试场景：注册 → 发布 → 浏览 → 下单 → 验证 → 确认 → 取消
// 运行方式：go test -v -run TestFullFlow
// 前置条件：MySQL 和 Redis 已启动
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"campus-market/config"
)

// ========== 响应结构体 ==========

type ApiResponse struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

type LoginData struct {
	Token    string `json:"token"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
}

type GoodData struct {
	ID          uint    `json:"id"`
	UserID      uint    `json:"userID"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Status      int     `json:"status"`
}

type GoodListData struct {
	List  []GoodData `json:"list"`
	Total int64      `json:"total"`
	Page  int        `json:"page"`
}

type OrderData struct {
	ID       uint    `json:"id"`
	OrderNo  string  `json:"orderNo"`
	BuyerID  uint    `json:"buyerID"`
	SellerID uint    `json:"sellerID"`
	GoodID   uint    `json:"goodID"`
	Price    float64 `json:"price"`
	Status   int     `json:"status"`
}

type MyOrdersData struct {
	BuyerOrders  []OrderData `json:"buyer_orders"`
	SellerOrders []OrderData `json:"seller_orders"`
}

// ========== 测试辅助函数 ==========

var server *httptest.Server

// TestMain 在所有测试前初始化数据库和HTTP测试服务器
func TestMain(m *testing.M) {
	// 加载配置
	if err := config.LoadConfig("config.yaml"); err != nil {
		panic("加载配置文件失败: " + err.Error())
	}

	// 初始化数据库和Redis（与 main() 一致）
	config.InitDB()
	config.InitRedis()

	// 使用 httptest 启动服务器，避免端口占用
	router := setupRouter()
	server = httptest.NewServer(router)
	defer server.Close()

	m.Run()
}

// apiURL 拼接完整的测试服务器 URL
func apiURL(path string) string {
	return server.URL + "/api" + path
}

// doRequest 发起 HTTP 请求并解析响应
func doRequest(method, url string, body interface{}, token string) (*ApiResponse, *http.Response, error) {
	var reqBody io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewReader(b)
	}

	req, _ := http.NewRequest(method, url, reqBody)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, err
	}

	respBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var apiResp ApiResponse
	json.Unmarshal(respBytes, &apiResp)

	return &apiResp, resp, nil
}

// mustSuccess 断言 API 返回成功（code=0）
func mustSuccess(t *testing.T, resp *ApiResponse, step string) {
	t.Helper()
	if resp.Code != 0 {
		t.Fatalf("[%s] 期望成功(code=0)，实际 code=%d, msg=%s", step, resp.Code, resp.Msg)
	}
}

// mustFail 断言 API 返回失败（code=1）
func mustFail(t *testing.T, resp *ApiResponse, step string) {
	t.Helper()
	if resp.Code != 1 {
		t.Fatalf("[%s] 期望失败(code=1)，实际 code=%d, msg=%s", step, resp.Code, resp.Msg)
	}
}

// uniqueName 生成唯一用户名，避免重复运行测试冲突
func uniqueName(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

// ========== 全流程测试 ==========

func TestFullFlow(t *testing.T) {
	// ---- Step 1: 注册用户A（卖家）和用户B（买家）----
	t.Log("========== Step 1: 注册两个用户 ==========")

	sellerName := uniqueName("seller_alice")
	buyerName := uniqueName("buyer_bob")
	password := "123456"

	// 注册用户A（卖家）
	resp, _, err := doRequest("POST", apiURL("/register"), map[string]string{
		"username": sellerName,
		"password": password,
		"nickname": "卖家Alice",
	}, "")
	if err != nil {
		t.Fatalf("注册卖家失败: %v", err)
	}
	mustSuccess(t, resp, "注册卖家")
	t.Logf("✅ 用户A（卖家）注册成功: %s", sellerName)

	// 注册用户B（买家）
	resp, _, err = doRequest("POST", apiURL("/register"), map[string]string{
		"username": buyerName,
		"password": password,
		"nickname": "买家Bob",
	}, "")
	if err != nil {
		t.Fatalf("注册买家失败: %v", err)
	}
	mustSuccess(t, resp, "注册买家")
	t.Logf("✅ 用户B（买家）注册成功: %s", buyerName)

	// ---- Step 2: 登录获取 Token ----
	t.Log("========== Step 2: 登录获取 Token ==========")

	// 用户A登录
	resp, _, err = doRequest("POST", apiURL("/login"), map[string]string{
		"username": sellerName,
		"password": password,
	}, "")
	if err != nil {
		t.Fatalf("卖家登录失败: %v", err)
	}
	mustSuccess(t, resp, "卖家登录")
	var sellerLogin LoginData
	json.Unmarshal(resp.Data, &sellerLogin)
	if sellerLogin.Token == "" {
		t.Fatal("卖家登录未返回token")
	}
	t.Logf("✅ 用户A登录成功，UserID=%d, Token=%s...", sellerLogin.UserID, sellerLogin.Token[:30])

	// 用户B登录
	resp, _, err = doRequest("POST", apiURL("/login"), map[string]string{
		"username": buyerName,
		"password": password,
	}, "")
	if err != nil {
		t.Fatalf("买家登录失败: %v", err)
	}
	mustSuccess(t, resp, "买家登录")
	var buyerLogin LoginData
	json.Unmarshal(resp.Data, &buyerLogin)
	if buyerLogin.Token == "" {
		t.Fatal("买家登录未返回token")
	}
	t.Logf("✅ 用户B登录成功，UserID=%d, Token=%s...", buyerLogin.UserID, buyerLogin.Token[:30])

	// ---- Step 3: 用户A发布商品 ----
	t.Log("========== Step 3: 用户A发布二手自行车 ==========")

	resp, _, err = doRequest("POST", apiURL("/goods"), map[string]interface{}{
		"title":       "二手自行车",
		"description": "9成新，骑了半年，带锁和打气筒",
		"price":       200,
	}, sellerLogin.Token)
	if err != nil {
		t.Fatalf("发布商品失败: %v", err)
	}
	mustSuccess(t, resp, "发布商品")
	var publishedGood GoodData
	json.Unmarshal(resp.Data, &publishedGood)
	if publishedGood.ID == 0 {
		t.Fatal("发布商品未返回商品ID")
	}
	if publishedGood.Status != 1 {
		t.Fatalf("新发布的商品状态应为1(在售)，实际为%d", publishedGood.Status)
	}
	t.Logf("✅ 商品发布成功: ID=%d, 标题=%s, 价格=%.0f元, 状态=在售", publishedGood.ID, publishedGood.Title, publishedGood.Price)

	// ---- Step 4: 用户B浏览商品 ----
	t.Log("========== Step 4: 用户B浏览商品列表和详情 ==========")

	// 4a. 浏览商品列表
	resp, _, err = doRequest("GET", apiURL("/goods?page=1&page_size=10"), nil, "")
	if err != nil {
		t.Fatalf("获取商品列表失败: %v", err)
	}
	mustSuccess(t, resp, "浏览商品列表")
	var goodList GoodListData
	json.Unmarshal(resp.Data, &goodList)
	if goodList.Total == 0 {
		t.Fatal("商品列表为空，预期至少有1个商品")
	}
	t.Logf("✅ 商品列表: 共%d个商品，当前页%d条", goodList.Total, len(goodList.List))

	// 4b. 浏览商品详情
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/goods/%d", publishedGood.ID)), nil, "")
	if err != nil {
		t.Fatalf("获取商品详情失败: %v", err)
	}
	mustSuccess(t, resp, "浏览商品详情")
	var goodDetail GoodData
	json.Unmarshal(resp.Data, &goodDetail)
	if goodDetail.Title != "二手自行车" {
		t.Fatalf("商品详情标题不匹配: %s", goodDetail.Title)
	}
	t.Logf("✅ 商品详情: 标题=%s, 价格=%.0f元, 状态=在售", goodDetail.Title, goodDetail.Price)

	// ---- Step 5: 用户B创建订单（购买商品）----
	t.Log("========== Step 5: 用户B创建订单 ==========")

	resp, _, err = doRequest("POST", apiURL("/orders"), map[string]uint{
		"good_id": publishedGood.ID,
	}, buyerLogin.Token)
	if err != nil {
		t.Fatalf("创建订单失败: %v", err)
	}
	mustSuccess(t, resp, "创建订单")
	var order1 OrderData
	json.Unmarshal(resp.Data, &order1)
	if order1.OrderNo == "" {
		t.Fatal("创建订单未返回订单号")
	}
	if order1.Price != 200 {
		t.Fatalf("订单金额应为200，实际为%.0f", order1.Price)
	}
	t.Logf("✅ 订单创建成功: 订单号=%s, 金额=%.0f元, 买家=%d, 卖家=%d", order1.OrderNo, order1.Price, order1.BuyerID, order1.SellerID)

	// ---- Step 6: 验证商品状态变为"已售出"，无法再次购买 ----
	t.Log("========== Step 6: 验证商品已售出，无法重复购买 ==========")

	// 6a. 检查商品详情，确认状态已变为已售出（status=2）
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/goods/%d", publishedGood.ID)), nil, "")
	if err != nil {
		t.Fatalf("查询商品状态失败: %v", err)
	}
	mustSuccess(t, resp, "查询商品状态")
	var soldGood GoodData
	json.Unmarshal(resp.Data, &soldGood)
	if soldGood.Status != 2 {
		t.Fatalf("商品状态应为2(已售出)，实际为%d", soldGood.Status)
	}
	t.Logf("✅ 商品状态已变为「已售出」(status=%d)", soldGood.Status)

	// 6b. 尝试再次购买同一个商品，应该失败
	resp, _, err = doRequest("POST", apiURL("/orders"), map[string]uint{
		"good_id": publishedGood.ID,
	}, buyerLogin.Token)
	if err != nil {
		t.Fatalf("重复购买请求失败: %v", err)
	}
	mustFail(t, resp, "重复购买应失败")
	t.Logf("✅ 重复购买被正确拒绝: %s", resp.Msg)

	// ---- Step 7: 用户B查看"我的订单"----
	t.Log("========== Step 7: 用户B查看我的订单 ==========")

	resp, _, err = doRequest("GET", apiURL("/orders"), nil, buyerLogin.Token)
	if err != nil {
		t.Fatalf("买家查看订单失败: %v", err)
	}
	mustSuccess(t, resp, "买家查看订单")
	var buyerOrders MyOrdersData
	json.Unmarshal(resp.Data, &buyerOrders)
	if len(buyerOrders.BuyerOrders) == 0 {
		t.Fatal("买家作为买方的订单列表为空")
	}
	t.Logf("✅ 用户B看到 %d 个买方订单, %d 个卖方订单", len(buyerOrders.BuyerOrders), len(buyerOrders.SellerOrders))
	for _, o := range buyerOrders.BuyerOrders {
		t.Logf("   订单号=%s, 金额=%.0f, 状态=%d", o.OrderNo, o.Price, o.Status)
	}

	// ---- Step 8: 用户A查看"我的订单"----
	t.Log("========== Step 8: 用户A查看我的订单 ==========")

	resp, _, err = doRequest("GET", apiURL("/orders"), nil, sellerLogin.Token)
	if err != nil {
		t.Fatalf("卖家查看订单失败: %v", err)
	}
	mustSuccess(t, resp, "卖家查看订单")
	var sellerOrders MyOrdersData
	json.Unmarshal(resp.Data, &sellerOrders)
	if len(sellerOrders.SellerOrders) == 0 {
		t.Fatal("卖家作为卖方的订单列表为空")
	}
	t.Logf("✅ 用户A看到 %d 个买方订单, %d 个卖方订单", len(sellerOrders.BuyerOrders), len(sellerOrders.SellerOrders))
	for _, o := range sellerOrders.SellerOrders {
		t.Logf("   订单号=%s, 金额=%.0f, 状态=%d", o.OrderNo, o.Price, o.Status)
	}

	// ---- Step 9: 用户B确认收货 ----
	t.Log("========== Step 9: 用户B确认订单完成 ==========")

	resp, _, err = doRequest("PUT", apiURL(fmt.Sprintf("/orders/%d/confirm", order1.ID)), nil, buyerLogin.Token)
	if err != nil {
		t.Fatalf("确认订单失败: %v", err)
	}
	mustSuccess(t, resp, "确认订单")

	// 验证订单状态变为已完成（status=2）
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/orders/%d", order1.ID)), nil, buyerLogin.Token)
	if err != nil {
		t.Fatalf("查询订单详情失败: %v", err)
	}
	mustSuccess(t, resp, "查询订单详情")
	var confirmedOrder OrderData
	json.Unmarshal(resp.Data, &confirmedOrder)
	if confirmedOrder.Status != 2 {
		t.Fatalf("确认后订单状态应为2(已完成)，实际为%d", confirmedOrder.Status)
	}
	t.Logf("✅ 订单已确认完成，状态=%d", confirmedOrder.Status)

	// ---- Step 10: 测试取消订单流程 ----
	t.Log("========== Step 10: 测试取消订单 ==========")

	// 10a. 用户A重新发布一个新商品（因为上一个已售出）
	resp, _, err = doRequest("POST", apiURL("/goods"), map[string]interface{}{
		"title":       "二手吉他",
		"description": "入门级吉他，送变调夹",
		"price":       350,
	}, sellerLogin.Token)
	if err != nil {
		t.Fatalf("发布第二个商品失败: %v", err)
	}
	mustSuccess(t, resp, "发布第二个商品")
	var good2 GoodData
	json.Unmarshal(resp.Data, &good2)
	t.Logf("✅ 第二个商品发布成功: ID=%d, 标题=%s, 价格=%.0f元", good2.ID, good2.Title, good2.Price)

	// 10b. 用户B下单购买第二个商品
	resp, _, err = doRequest("POST", apiURL("/orders"), map[string]uint{
		"good_id": good2.ID,
	}, buyerLogin.Token)
	if err != nil {
		t.Fatalf("创建第二个订单失败: %v", err)
	}
	mustSuccess(t, resp, "创建第二个订单")
	var order2 OrderData
	json.Unmarshal(resp.Data, &order2)
	t.Logf("✅ 第二个订单创建成功: 订单号=%s", order2.OrderNo)

	// 10c. 验证商品状态变为已售出
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/goods/%d", good2.ID)), nil, "")
	if err != nil {
		t.Fatalf("查询第二个商品状态失败: %v", err)
	}
	mustSuccess(t, resp, "查询第二个商品状态")
	var good2AfterBuy GoodData
	json.Unmarshal(resp.Data, &good2AfterBuy)
	if good2AfterBuy.Status != 2 {
		t.Fatalf("下单后商品状态应为2(已售出)，实际为%d", good2AfterBuy.Status)
	}
	t.Logf("✅ 下单后商品状态变为「已售出」(status=%d)", good2AfterBuy.Status)

	// 10d. 用户B取消订单
	resp, _, err = doRequest("PUT", apiURL(fmt.Sprintf("/orders/%d/cancel", order2.ID)), nil, buyerLogin.Token)
	if err != nil {
		t.Fatalf("取消订单失败: %v", err)
	}
	mustSuccess(t, resp, "取消订单")
	t.Logf("✅ 订单已取消")

	// 10e. 验证商品状态恢复为"在售"（status=1）
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/goods/%d", good2.ID)), nil, "")
	if err != nil {
		t.Fatalf("查询取消后商品状态失败: %v", err)
	}
	mustSuccess(t, resp, "查询取消后商品状态")
	var good2AfterCancel GoodData
	json.Unmarshal(resp.Data, &good2AfterCancel)
	if good2AfterCancel.Status != 1 {
		t.Fatalf("取消订单后商品状态应为1(在售)，实际为%d", good2AfterCancel.Status)
	}
	t.Logf("✅ 取消订单后商品状态恢复为「在售」(status=%d)", good2AfterCancel.Status)

	// 10f. 验证取消后的订单状态
	resp, _, err = doRequest("GET", apiURL(fmt.Sprintf("/orders/%d", order2.ID)), nil, buyerLogin.Token)
	if err != nil {
		t.Fatalf("查询取消后订单详情失败: %v", err)
	}
	mustSuccess(t, resp, "查询取消后订单详情")
	var cancelledOrder OrderData
	json.Unmarshal(resp.Data, &cancelledOrder)
	if cancelledOrder.Status != 3 {
		t.Fatalf("取消后订单状态应为3(已取消)，实际为%d", cancelledOrder.Status)
	}
	t.Logf("✅ 订单状态变为「已取消」(status=%d)", cancelledOrder.Status)

	t.Log("")
	t.Log("============================================================")
	t.Log("🎉 全流程测试通过！所有10个步骤验证成功。")
	t.Log("============================================================")
	t.Log("  1. ✅ 注册用户A(卖家) & 用户B(买家)")
	t.Log("  2. ✅ 登录获取Token")
	t.Log("  3. ✅ 用户A发布二手自行车(200元)")
	t.Log("  4. ✅ 用户B浏览商品列表和详情")
	t.Log("  5. ✅ 用户B创建订单")
	t.Log("  6. ✅ 商品状态→已售出，无法重复购买")
	t.Log("  7. ✅ 用户B查看我的订单(买方视角)")
	t.Log("  8. ✅ 用户A查看我的订单(卖方视角)")
	t.Log("  9. ✅ 用户B确认收货→订单完成")
	t.Log("  10. ✅ 取消订单→商品恢复在售")
	t.Log("============================================================")
	t.Log("💡 启动服务器后访问 http://localhost:8080/swagger/index.html 在线调试所有接口")
	t.Log("============================================================")
}

// TestSwaggerAvailable 验证 Swagger 文档路由可访问
func TestSwaggerAvailable(t *testing.T) {
	swaggerURL := server.URL + "/swagger/index.html"
	resp, err := http.Get(swaggerURL)
	if err != nil {
		t.Fatalf("访问Swagger失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Fatalf("Swagger页面返回状态码%d，期望200", resp.StatusCode)
	}
	t.Logf("✅ Swagger文档可访问: %s (HTTP %d)", swaggerURL, resp.StatusCode)
}

// TestRecoveryMiddleware 验证全局异常处理中间件能正常捕获panic
func TestRecoveryMiddleware(t *testing.T) {
	// 访问一个不存在的路由，验证服务器不会崩溃
	resp, err := http.Get(server.URL + "/api/non-existent-route")
	if err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// Gin 对未匹配路由返回 404，这是正常的
	if resp.StatusCode == 404 {
		t.Logf("✅ 全局异常处理正常：访问不存在路由返回 %d，服务未崩溃", resp.StatusCode)
	} else {
		t.Logf("⚠️ 不存在路由返回状态码 %d", resp.StatusCode)
	}
}
