package db

import (
	"github.com/puoxiu/MRG/internal/model"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(dsn string) error {
    var err error
    DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
    if err != nil {
        return err
    }

    // 自动迁移数据表
    return DB.AutoMigrate(&model.Rule{})
}