package api

import (
	"fmt"
	"net/http"
	"strings"

	"admin-server/global"

	"github.com/gin-gonic/gin"
)

// ListTables 获取数据库所有表名
func CodegenListTables(c *gin.Context) {
	var tables []string
	rows, err := global.DB.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name").Rows()
	if err != nil {
		// 尝试MySQL语法
		rows, err = global.DB.Raw("SHOW TABLES").Rows()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取表列表失败"})
			return
		}
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		rows.Scan(&name)
		tables = append(tables, name)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tables})
}

// TableColumn 表字段信息
type TableColumn struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Comment string `json:"comment"`
}

// GetTableColumns 获取表字段
func CodegenGetColumns(c *gin.Context) {
	table := c.Param("table")
	var columns []TableColumn

	// SQLite
	rows, err := global.DB.Raw(fmt.Sprintf("PRAGMA table_info(%s)", table)).Rows()
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cid int
			var name, colType string
			var notNull int
			var dfltValue interface{}
			var pk int
			rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk)
			columns = append(columns, TableColumn{Name: name, Type: colType})
		}
		if len(columns) > 0 {
			c.JSON(http.StatusOK, gin.H{"code": 0, "data": columns})
			return
		}
	}

	// MySQL fallback
	rows2, err := global.DB.Raw(fmt.Sprintf("SHOW FULL COLUMNS FROM %s", table)).Rows()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取字段失败"})
		return
	}
	defer rows2.Close()
	colsInfo, _ := rows2.Columns()
	for rows2.Next() {
		vals := make([]interface{}, len(colsInfo))
		ptrs := make([]interface{}, len(colsInfo))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		rows2.Scan(ptrs...)
		name := fmt.Sprintf("%s", vals[0])
		colType := fmt.Sprintf("%s", vals[1])
		comment := ""
		if len(vals) > 8 && vals[8] != nil {
			comment = fmt.Sprintf("%s", vals[8])
		}
		columns = append(columns, TableColumn{Name: name, Type: colType, Comment: comment})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": columns})
}

// GenerateCode 代码生成
func CodegenGenerate(c *gin.Context) {
	var req struct {
		TableName string `json:"tableName"`
		Columns   []struct {
			Name      string `json:"name"`
			Type      string `json:"type"`
			Label     string `json:"label"`
			InTable   bool   `json:"inTable"`
			InForm    bool   `json:"inForm"`
			InSearch  bool   `json:"inSearch"`
			Required  bool   `json:"required"`
			FormType  string `json:"formType"` // input/select/switch/textarea/number/date
		} `json:"columns"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}

	structName := toPascalCase(req.TableName)

	// Generate Go Model
	modelCode := fmt.Sprintf("package model\n\nimport \"time\"\n\ntype %s struct {\n", structName)
	for _, col := range req.Columns {
		goType := sqlTypeToGo(col.Type)
		modelCode += fmt.Sprintf("\t%s %s `json:\"%s\" gorm:\"column:%s\"`\n", toPascalCase(col.Name), goType, col.Name, col.Name)
	}
	modelCode += fmt.Sprintf("}\n\nfunc (%s) TableName() string {\n\treturn \"%s\"\n}\n", structName, req.TableName)

	// Generate Go API
	apiCode := generateAPICode(structName, req.TableName)

	// Generate Frontend TSX
	tsxCode := generateFrontendCode(structName, req.TableName, req.Columns)

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"model": modelCode,
			"api":   apiCode,
			"tsx":   tsxCode,
		},
	})
}

func toPascalCase(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

func sqlTypeToGo(sqlType string) string {
	t := strings.ToLower(sqlType)
	if strings.Contains(t, "int") {
		return "int"
	}
	if strings.Contains(t, "float") || strings.Contains(t, "double") || strings.Contains(t, "decimal") {
		return "float64"
	}
	if strings.Contains(t, "bool") {
		return "bool"
	}
	if strings.Contains(t, "time") || strings.Contains(t, "date") {
		return "time.Time"
	}
	return "string"
}

func generateAPICode(structName, tableName string) string {
	return fmt.Sprintf(`package api

import (
	"net/http"
	"strconv"
	"admin-server/global"
	"admin-server/model"
	"github.com/gin-gonic/gin"
)

func List%s(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	var total int64
	var list []model.%s
	global.DB.Model(&model.%s{}).Count(&total)
	global.DB.Order("id DESC").Offset((page-1)*pageSize).Limit(pageSize).Find(&list)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list, "total": total}})
}

func Create%s(c *gin.Context) {
	var req model.%s
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	global.DB.Create(&req)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": req})
}

func Delete%s(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&model.%s{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已删除"})
}
`, structName, structName, structName, structName, structName, structName, structName)
}

func generateFrontendCode(structName, tableName string, columns []struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Label    string `json:"label"`
	InTable  bool   `json:"inTable"`
	InForm   bool   `json:"inForm"`
	InSearch bool   `json:"inSearch"`
	Required bool   `json:"required"`
	FormType string `json:"formType"`
}) string {
	var tableCols, formItems strings.Builder
	for _, col := range columns {
		if col.InTable {
			tableCols.WriteString(fmt.Sprintf("    { title: '%s', dataIndex: '%s' },\n", col.Label, col.Name))
		}
		if col.InForm {
			req := ""
			if col.Required {
				req = " rules={[{ required: true }]}"
			}
			formItems.WriteString(fmt.Sprintf("          <Form.Item label=\"%s\" field=\"%s\"%s>\n            <Input placeholder=\"请输入%s\" />\n          </Form.Item>\n", col.Label, col.Name, req, col.Label))
		}
	}

	return fmt.Sprintf(`import { useState, useEffect } from 'react';
import { Table, Button, Modal, Form, Input, Space, Message, PageHeader, Card } from '@arco-design/web-react';
import request from '../../api/request';

export default function %sPage() {
  const [data, setData] = useState([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await request.get('/%s', { params: { page, pageSize: 10 } });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } finally { setLoading(false); }
  };

  useEffect(() => { fetchData(); }, [page]);

  const columns = [
%s    { title: '操作', render: (_, record) => (
      <Button type="text" status="danger" size="small"
        onClick={async () => { await request.delete('/%s/' + record.id); Message.success('已删除'); fetchData(); }}>
        删除
      </Button>
    )},
  ];

  return (
    <Space direction="vertical" size="large" style={{ width: '100%%' }}>
      <PageHeader title="%s管理"
        style={{ background: 'var(--color-bg-2)', padding: '16px 20px', borderRadius: 4 }}
        extra={<Button type="primary" onClick={() => setModalVisible(true)}>新增</Button>} />
      <Card bordered={false}>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false}
          pagination={{ current: page, total, onChange: setPage, showTotal: true }} />
      </Card>
      <Modal title="新增" visible={modalVisible} onCancel={() => setModalVisible(false)}
        onOk={async () => {
          const values = await form.validate();
          await request.post('/%s', values);
          Message.success('创建成功'); setModalVisible(false); form.resetFields(); fetchData();
        }}>
        <Form form={form} layout="vertical">
%s        </Form>
      </Modal>
    </Space>
  );
}
`, structName, tableName, tableCols.String(), tableName, structName, tableName, formItems.String())
}
