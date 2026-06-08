package main 

import(
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Account struct{
	gorm.Model
	Name string
	Balance int
}

func main(){
	dsn := "root:root123@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, _:= gorm.Open(mysql.Open(dsn),&gorm.Config{})
	db.AutoMigrate(&Account{})

    db.Create(&Account{Name:"张三",Balance:1000})
	db.Create(&Account{Name:"李四",Balance:1000})
    
	
	tx := db.Begin()
	if tx.Error != nil{
		panic(tx.Error)
	}

	result := tx.Model(&Account{}).Where("name = ?","张三").Update("balance",gorm.Expr("balance - ?",100))
	if result.Error != nil || result.RowsAffected == 0{
		tx.Rollback()
		println("张三扣钱时失败")
		return
	}

	result = tx.Model(&Account{}).Where("name = ?","李四").Update("balance",gorm.Expr("balance + ?",100))
	if result.Error != nil || result.RowsAffected == 0{
		tx.Rollback()
		println("李四加钱时失败")
		return
	}

	tx.Commit()
    println("转账成功")


} 
