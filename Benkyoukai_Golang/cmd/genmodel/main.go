// Command genmodel reads the development MySQL schema and generates GORM models.
// Run it from the Go module root: go run ./cmd/genmodel
package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func main() {
	if _, err := os.Stat("go.mod"); err != nil {
		log.Fatal("run this command from the Benkyoukai_Golang directory")
	}

	dsn := os.Getenv("BENKYOUKAI_DSN")
	if dsn == "" {
		loc, err := time.LoadLocation("Asia/Shanghai")
		if err != nil {
			log.Fatal(err)
		}
		cfg := mysqldriver.NewConfig()
		cfg.User = "benkyoukai"
		cfg.Passwd = envOrDefault("MYSQL_PASSWORD", "benkyoukai_dev")
		cfg.Net = "tcp"
		cfg.Addr = net.JoinHostPort("127.0.0.1", envOrDefault("MYSQL_PORT", "3306"))
		cfg.DBName = "benkyoukai"
		cfg.ParseTime = true
		cfg.Loc = loc
		cfg.Params = map[string]string{"charset": "utf8mb4"}
		cfg.Timeout = 5 * time.Second
		dsn = cfg.FormatDSN()
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("connect to MySQL: ", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	g := gen.NewGenerator(gen.Config{
		OutPath:             "internal/query", // no query code is emitted without ApplyBasic
		ModelPkgPath:        "model",          // models go into internal/model
		FieldNullable:       true,
		FieldCoverable:      true,
		FieldSignable:       true,
		FieldWithIndexTag:   true,
		FieldWithTypeTag:    true,
		FieldWithDefaultTag: true,
	})
	g.UseDB(db)

	// Article is already defined in internal/model/article.go; preserve it.
	// Explicit names keep the original single-word/camel-case table names intact.
	g.GenerateModelAs("articlelike", "ArticleLike")
	g.GenerateModelAs("comment", "Comment")
	g.GenerateModelAs("commentlike", "CommentLike")
	g.GenerateModelAs("kaiwa", "Kaiwa",
		gen.FieldRename("AudioRootDirPath", "AudioRootDirPath"),
		gen.FieldRename("parentId", "ParentID"),
		gen.FieldRename("isFile", "IsFile"))
	g.GenerateModelAs("sys_menu", "SysMenu")
	g.GenerateModelAs("sys_menu_role", "SysMenuRole")
	g.GenerateModelAs("sys_role", "SysRole", gen.FieldRename("createDate", "CreateDate"))
	g.GenerateModelAs("sys_user", "SysUser",
		gen.FieldRename("createDate", "CreateDate"),
		gen.FieldRename("updateDate", "UpdateDate"),
		gen.FieldJSONTag("password", "-"))
	g.GenerateModelAs("sys_user_role", "SysUserRole")
	g.GenerateModelAs("userfavorite", "UserFavorite")
	g.Execute()

	fmt.Println("Generated 10 models; kept the existing Article model.")
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
