//商业业务逻辑层
package service

import(
	"campus-market/config"
	"campus-market/model"
	"fmt"
	"time"
	"encoding/json"
)

//CreateGood创建商品
func CreateGood(good * model.Good) error{
	return config.DB.Create(good).Error
}

//GetGoodByID根据ID查询单个商品(带Redis缓存)
func GetGoodByID(id uint)(*model.Good,error){
	//1.生成Redis的key，格式：good：商品ID
	key := fmt.Sprintf("good:%d",id)

	//2.先查Redis
	val, err := config.RDB.Get(config.Ctx,key).Result()
	if err == nil{
		//Redis有数据，反序列化为Good结构体返回
		var good model.Good
		json.Unmarshal([]byte(val),&good)
		return &good,nil
	}
	//3.Redis没有，查Mysql
	var good model.Good
	if err := config.DB.First(&good,id).Error;err != nil{
		return &good,err
	}

	//4.写入Redis,设置过期时间1小时
	goodJson, _ := json.Marshal(good)
	config.RDB.Set(config.Ctx,key,goodJson, time.Hour)

	return &good,nil
}

//GetGoodsList分页查询在售商品列表
func GetGoodsList(page,pageSize int)([]model.Good,int64,error){
	var goods []model.Good
	var total int64

	//查询符合条件的商品总数
	if err := config.DB.Model(&model.Good{}).Where("status = ?",1).Count(&total).Error; err != nil{
		return nil, 0, err
	}

	//2.计算偏移量:(当前页-1)*每页条数
	offset := (page - 1) * pageSize

	//3.查询分页数据,只查状态为1(在售)的商品
	if err := config.DB.Where("status = ?",1).Offset(offset).Limit(pageSize).Find(&goods).Error; err != nil{
		return nil, 0, err
	}

	return goods,total,nil
}

// InvalidateGoodCache 删除商品Redis缓存（商品数据变更时必须调用）
func InvalidateGoodCache(id uint) {
	key := fmt.Sprintf("good:%d", id)
	config.RDB.Del(config.Ctx, key)
}

// UpdateGood更新商品信息（同时清除Redis缓存）
func UpdateGood(good *model.Good) error {
	if err := config.DB.Save(good).Error; err != nil {
		return err
	}
	InvalidateGoodCache(good.ID)
	return nil
}

// DeleteGood删除商品（同时清除Redis缓存）
func DeleteGood(id, userID uint) error {
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&model.Good{}).Error; err != nil {
		return err
	}
	InvalidateGoodCache(id)
	return nil
}

//SearchGoods搜索商品
func SearchGoods(keyword string,page,pageSize int)([]model.Good,int64,error){
	var goods []model.Good
	var total int64

	//模糊查询标题包含关键词的在售商品
	query := config.DB.Model(&model.Good{}).Where("status = ? AND title LIKE ?",1, "%"+keyword+"%" )


	//查询总数
	if err := query.Count(&total).Error; err != nil{
		return nil,0,err
	}

	//分页查询
	offset := (page -1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&goods).Error; err != nil{
		return nil,0, err 
	}

	return goods, total,nil
}

