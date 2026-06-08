//编写密码工具函数
package utils

import(
	"golang.org/x/crypto/bcrypt"
)

//HashPassword密码加密
func HashPassword(password string)(string,error){
	//bcrypt.DefaultCost=10,成本越高，加密越慢，安全性越高
	bytes,err := bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	return string(bytes),err
}

//CheckPassword验证密码
func CheckPassword(password,hash string)bool{
	err  := bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))
	return err == nil
}