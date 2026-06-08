//用户业务逻辑
package service

import(
	"campus-market/config"
	"campus-market/model"
)
//创建用户
func CreateUser(user *model.User) error{
	return config.DB.Create(user).Error
}
//根据用户名查询用户
func GetUserByUsername(username string)(*model.User,error){
    var user  model.User
	err := config.DB.Where("username = ?",username).First(&user).Error
	return &user,err
}

//根据ID查询用户
func GetUserByID(id uint)(*model.User,error){
	var user model.User
	err := config.DB.First(&user,id).Error
	return &user,err
}

