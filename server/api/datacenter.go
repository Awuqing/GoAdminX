package api

import (
	"fmt"
	"strings"

	"admin-server/common"
	"admin-server/global"
	"admin-server/model"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type DataCenterAPI struct{}

func NewDataCenterAPI() *DataCenterAPI { return &DataCenterAPI{} }

func (a *DataCenterAPI) ListDataSources(c *gin.Context) {
	var sources []model.DataSource
	global.DB.Order("id ASC").Find(&sources)
	common.Success(c, sources)
}

func (a *DataCenterAPI) GetDataSource(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	common.Success(c, ds)
}

func (a *DataCenterAPI) CreateDataSource(c *gin.Context) {
	var req model.DataSourceCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	ds := model.DataSource{
		Name: req.Name, Type: req.Type, Host: req.Host, Port: req.Port,
		DBName: req.DBName, Username: req.Username, Password: req.Password,
		Charset: req.Charset, Status: req.Status, Remark: req.Remark,
	}
	if err := global.DB.Create(&ds).Error; err != nil {
		common.Fail(c, common.CodeInternalError, "创建失败")
		return
	}
	common.Success(c, ds)
}

func (a *DataCenterAPI) UpdateDataSource(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.DataSourceUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	updates := map[string]interface{}{
		"name": req.Name, "type": req.Type, "host": req.Host,
		"port": req.Port, "db_name": req.DBName, "username": req.Username,
		"charset": req.Charset, "status": req.Status, "remark": req.Remark,
	}
	if req.Password != "" {
		updates["password"] = req.Password
	}
	global.DB.Model(&ds).Updates(updates)
	common.SuccessWithMessage(c, "更新成功")
}

func (a *DataCenterAPI) DeleteDataSource(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	global.DB.Delete(&model.DataSource{}, id)
	common.SuccessWithMessage(c, "删除成功")
}

func (a *DataCenterAPI) TestConnection(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	db, err := connectDataSource(&ds)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "连接失败: "+err.Error())
		return
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	common.SuccessWithMessage(c, "连接成功")
}

func (a *DataCenterAPI) ListTables(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	db, err := connectDataSource(&ds)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "连接失败: "+err.Error())
		return
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	var tables []string
	switch ds.Type {
	case "mysql":
		db.Raw("SHOW TABLES").Scan(&tables)
	case "postgres":
		db.Raw("SELECT tablename FROM pg_tables WHERE schemaname = 'public'").Scan(&tables)
	case "sqlite":
		db.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&tables)
	}
	common.Success(c, tables)
}

func (a *DataCenterAPI) ListColumns(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	table := c.Param("table")
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	db, err := connectDataSource(&ds)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "连接失败: "+err.Error())
		return
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	type ColumnInfo struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		Comment string `json:"comment"`
	}
	var columns []ColumnInfo
	switch ds.Type {
	case "mysql":
		db.Raw("SELECT COLUMN_NAME as name, COLUMN_TYPE as type, COLUMN_COMMENT as comment FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION", ds.DBName, table).Scan(&columns)
	case "postgres":
		db.Raw("SELECT column_name as name, data_type as type, '' as comment FROM information_schema.columns WHERE table_name = ? ORDER BY ordinal_position", table).Scan(&columns)
	}
	common.Success(c, columns)
}

func (a *DataCenterAPI) ExecuteQuery(c *gin.Context) {
	id, err := common.GetIDParam(c)
	if err != nil {
		common.Fail(c, common.CodeInvalidParams, "无效的ID")
		return
	}
	var req model.SQLQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		common.Fail(c, common.CodeInvalidParams, err.Error())
		return
	}
	sqlUpper := strings.TrimSpace(strings.ToUpper(req.SQL))
	if !strings.HasPrefix(sqlUpper, "SELECT") {
		common.Fail(c, common.CodeForbidden, "仅允许执行 SELECT 查询")
		return
	}
	for _, kw := range []string{"DROP", "DELETE", "UPDATE", "INSERT", "ALTER", "TRUNCATE", "CREATE"} {
		if strings.Contains(sqlUpper, kw) {
			common.Fail(c, common.CodeForbidden, "查询包含禁止操作: "+kw)
			return
		}
	}
	var ds model.DataSource
	if err := global.DB.First(&ds, id).Error; err != nil {
		common.Fail(c, common.CodeNotFound, "数据源不存在")
		return
	}
	db, err := connectDataSource(&ds)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "连接失败: "+err.Error())
		return
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	if !strings.Contains(sqlUpper, "LIMIT") {
		req.SQL = req.SQL + " LIMIT 200"
	}
	rows, err := sqlDB.Query(req.SQL)
	if err != nil {
		common.Fail(c, common.CodeInternalError, "查询失败: "+err.Error())
		return
	}
	defer rows.Close()

	cols, _ := rows.Columns()
	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		rows.Scan(valuePtrs...)
		row := make(map[string]interface{})
		for i, col := range cols {
			if b, ok := values[i].([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = values[i]
			}
		}
		results = append(results, row)
	}
	common.Success(c, gin.H{"columns": cols, "rows": results, "total": len(results)})
}

func connectDataSource(ds *model.DataSource) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch ds.Type {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			ds.Username, ds.Password, ds.Host, ds.Port, ds.DBName, ds.Charset)
		dialector = mysql.Open(dsn)
	case "postgres":
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			ds.Host, ds.Port, ds.Username, ds.Password, ds.DBName)
		dialector = postgres.Open(dsn)
	case "sqlite":
		dialector = sqlite.Open(ds.DBName)
	default:
		return nil, fmt.Errorf("不支持的数据库类型: %s", ds.Type)
	}
	return gorm.Open(dialector, &gorm.Config{})
}
