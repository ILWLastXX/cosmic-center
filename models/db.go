package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	_ "github.com/go-sql-driver/mysql"
)

var (
	// DB 全局数据库连接池
	DB *sql.DB
	// DBType 数据库类型
	DBType string
	// DBHost 数据库主机
	DBHost string
	// DBPort 数据库端口
	DBPort string
	// DBUser 数据库用户名
	DBUser string
	// DBPass 数据库密码
	DBPass string
	// DBName 数据库名称
	DBName string
	// DBCharset 数据库字符集
	DBCharset string
	// DBMaxIdle 最大空闲连接数
	DBMaxIdle int
	// DBMaxActive 最大活跃连接数
	DBMaxActive int
	// DBConnTimeout 连接超时时间(秒)
	DBConnTimeout int
	// DBShowSQL 是否显示SQL日志
	DBShowSQL bool
	// DBLogLevel 日志级别
	DBLogLevel string
)

func InitDB() {
	getDBConfig()
	// 构建连接字符串
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		DBUser, DBPass, DBHost, DBPort, DBName, DBCharset)
	// 打开数据库连接
	var err error
	DB, err = sql.Open(DBType, dsn)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	// 设置连接池参数
	DB.SetMaxIdleConns(DBMaxIdle)
	DB.SetMaxOpenConns(DBMaxActive)
	DB.SetConnMaxLifetime(time.Duration(DBConnTimeout) * time.Second)

	// 验证连接是否正常
	if err = DB.Ping(); err != nil {
		log.Printf("数据库连接验证失败: %v", err)
		log.Printf("尝试创建数据库: %s", DBName)

		// 数据库可能不存在，尝试连接到MySQL服务器的默认数据库
		tempDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
			DBUser, DBPass, DBHost, DBPort, "mysql", DBCharset)

		tempDB, err := sql.Open(DBType, tempDSN)
		if err != nil {
			log.Fatalf("连接到MySQL服务器失败: %v", err)
		}
		defer tempDB.Close()

		// 验证临时连接是否正常
		if err = tempDB.Ping(); err != nil {
			log.Fatalf("临时连接验证失败: %v", err)
		}

		// 创建数据库
		createDBQuery := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s DEFAULT CHARACTER SET %s COLLATE %s_unicode_ci",
			DBName, DBCharset, DBCharset)
		_, err = tempDB.Exec(createDBQuery)
		if err != nil {
			log.Fatalf("创建数据库失败: %v", err)
		}
		log.Printf("创建数据库成功: %s", DBName)

		// 关闭旧连接并重新连接到新创建的数据库
		DB.Close()
		DB, err = sql.Open(DBType, dsn)
		if err != nil {
			log.Fatalf("重新连接数据库失败: %v", err)
		}

		// 重新设置连接池参数
		DB.SetMaxIdleConns(DBMaxIdle)
		DB.SetMaxOpenConns(DBMaxActive)
		DB.SetConnMaxLifetime(time.Duration(DBConnTimeout) * time.Second)

		// 重新验证连接
		if err = DB.Ping(); err != nil {
			log.Fatalf("数据库连接验证失败: %v", err)
		}
	}

	// 记录连接成功日志
	log.Printf("数据库连接成功: %s@%s:%s/%s", DBUser, DBHost, DBPort, DBName)
	log.Printf("数据库连接池设置 - 最大空闲: %d, 最大活跃: %d, 超时: %d秒",
		DBMaxIdle, DBMaxActive, DBConnTimeout)
}

func getDBConfig() {
	// 获取当前运行模式
	runMode := beego.BConfig.RunMode
	log.Printf("当前运行模式1: %s", runMode)

	// 在beego中，当使用section格式（[dev]、[test]、[prod]）时，不需要添加前缀
	// 系统会根据当前runMode自动从对应的section中读取配置

	// 获取数据库类型，并设置默认值为mysql
	dbTypeVal, err := beego.AppConfig.String("db_type")
	if err != nil || dbTypeVal == "" {
		dbTypeVal = "mysql"
		log.Printf("未找到数据库类型配置，使用默认值: %s", dbTypeVal)
	}
	DBType = dbTypeVal

	// 获取数据库主机
	dbHostVal, err := beego.AppConfig.String("db_host")
	if err != nil || dbHostVal == "" {
		dbHostVal = "localhost"
		log.Printf("未找到数据库主机配置，使用默认值: %s", dbHostVal)
	}
	DBHost = dbHostVal

	// 获取数据库端口
	dbPortVal, err := beego.AppConfig.String("db_port")
	if err != nil || dbPortVal == "" {
		dbPortVal = "3306"
		log.Printf("未找到数据库端口配置，使用默认值: %s", dbPortVal)
	}
	DBPort = dbPortVal

	// 获取数据库用户名
	dbUserVal, err := beego.AppConfig.String("db_user")
	if err != nil || dbUserVal == "" {
		dbUserVal = "root"
		log.Printf("未找到数据库用户名配置，使用默认值: %s", dbUserVal)
	}
	DBUser = dbUserVal

	// 获取数据库密码
	dbPassVal, _ := beego.AppConfig.String("db_pass")
	DBPass = dbPassVal

	// 获取数据库名称
	dbNameVal, err := beego.AppConfig.String("db_name")
	if err != nil || dbNameVal == "" {
		dbNameVal = "tourism_" + runMode
		log.Printf("未找到数据库名称配置，使用默认值: %s", dbNameVal)
	}
	DBName = dbNameVal

	// 获取数据库字符集
	dbCharsetVal, err := beego.AppConfig.String("db_charset")
	if err != nil || dbCharsetVal == "" {
		dbCharsetVal = "utf8mb4"
		log.Printf("未找到数据库字符集配置，使用默认值: %s", dbCharsetVal)
	}
	DBCharset = dbCharsetVal

	// 获取最大空闲连接数
	dbMaxIdleVal, err := beego.AppConfig.Int("db_max_idle")
	if err != nil || dbMaxIdleVal <= 0 {
		// 根据环境设置不同的默认值
		switch runMode {
		case "prod":
			dbMaxIdleVal = 20
		case "test":
			dbMaxIdleVal = 5
		default:
			dbMaxIdleVal = 10
		}
		log.Printf("未找到最大空闲连接数配置，使用默认值: %d", dbMaxIdleVal)
	}
	DBMaxIdle = dbMaxIdleVal

	// 获取最大活跃连接数
	dbMaxActiveVal, err := beego.AppConfig.Int("db_max_active")
	if err != nil || dbMaxActiveVal <= 0 {
		// 根据环境设置不同的默认值
		switch runMode {
		case "prod":
			dbMaxActiveVal = 200
		case "test":
			dbMaxActiveVal = 50
		default:
			dbMaxActiveVal = 100
		}
		log.Printf("未找到最大活跃连接数配置，使用默认值: %d", dbMaxActiveVal)
	}
	DBMaxActive = dbMaxActiveVal

	// 获取连接超时时间
	dbConnTimeoutVal, err := beego.AppConfig.Int("db_conn_timeout")
	if err != nil || dbConnTimeoutVal <= 0 {
		dbConnTimeoutVal = 30
		log.Printf("未找到连接超时时间配置，使用默认值: %d秒", dbConnTimeoutVal)
	}
	DBConnTimeout = dbConnTimeoutVal

	// 获取是否显示SQL日志
	dbShowSQLVal, _ := beego.AppConfig.Bool("db_show_sql")
	DBShowSQL = dbShowSQLVal

	// 获取日志级别
	dbLogLevelVal, err := beego.AppConfig.String("db_log_level")
	if err != nil || dbLogLevelVal == "" {
		// 根据环境设置不同的默认值
		if runMode == "prod" {
			dbLogLevelVal = "info"
		} else {
			dbLogLevelVal = "debug"
		}
		log.Printf("未找到日志级别配置，使用默认值: %s", dbLogLevelVal)
	}
	DBLogLevel = dbLogLevelVal

	// 记录当前使用的配置
	log.Printf("当前运行模式: %s, 数据库: %s, 驱动类型: %s", runMode, DBName, DBType)
}

func CloseDB() {
	if DB != nil {
		if err := DB.Close(); err != nil {
			log.Printf("数据库连接关闭失败: %v", err)
		} else {
			log.Println("数据库连接已关闭")
		}
	}
}
