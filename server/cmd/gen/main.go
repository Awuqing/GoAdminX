package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"
)

func main() {
	name := flag.String("name", "", "模型名称 (首字母大写, 如: Article)")
	table := flag.String("table", "", "数据库表名 (如: articles)")
	fields := flag.String("fields", "", "字段定义 (格式: name:type,name:type 如: title:string,content:text,status:int)")
	output := flag.String("output", "..", "输出根目录")
	flag.Parse()

	if *name == "" || *table == "" {
		fmt.Println("用法: go run cmd/gen/main.go -name Article -table articles -fields \"title:string,content:text,status:int\"")
		os.Exit(1)
	}

	g := &Generator{
		Name:      *name,
		LowerName: lcFirst(*name),
		Table:     *table,
		Fields:    parseFields(*fields),
		OutputDir: *output,
	}

	fmt.Printf("🚀 正在生成 %s 模块代码...\n", g.Name)

	if err := g.Generate(); err != nil {
		fmt.Printf("❌ 生成失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ 代码生成完成！")
	fmt.Println("📁 生成的文件:")
	fmt.Printf("   - model/%s.go\n", g.LowerName)
	fmt.Printf("   - repository/%s.go\n", g.LowerName)
	fmt.Printf("   - service/%s.go\n", g.LowerName)
	fmt.Printf("   - api/%s.go\n", g.LowerName)
	fmt.Printf("   - ../web/src/pages/%s/index.tsx (前端页面)\n", g.LowerName)
	fmt.Println("\n⚠️  请手动将生成的路由注册到 initialize/router.go")
}

type Field struct {
	Name     string
	Type     string
	GoType   string
	JSONName string
	GormTag  string
}

type Generator struct {
	Name      string
	LowerName string
	Table     string
	Fields    []Field
	OutputDir string
}

func parseFields(raw string) []Field {
	if raw == "" {
		return nil
	}
	var fields []Field
	for _, f := range strings.Split(raw, ",") {
		parts := strings.SplitN(strings.TrimSpace(f), ":", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		typ := strings.TrimSpace(parts[1])
		fields = append(fields, Field{
			Name:     ucFirst(name),
			Type:     typ,
			GoType:   toGoType(typ),
			JSONName: lcFirst(name),
			GormTag:  toGormTag(name, typ),
		})
	}
	return fields
}

func toGoType(t string) string {
	switch t {
	case "int", "integer":
		return "int"
	case "int64", "bigint":
		return "int64"
	case "float", "decimal":
		return "float64"
	case "bool", "boolean":
		return "bool"
	case "text":
		return "string"
	case "time", "datetime":
		return "time.Time"
	default:
		return "string"
	}
}

func toGormTag(name, t string) string {
	switch t {
	case "text":
		return fmt.Sprintf(`gorm:"type:text;comment:%s"`, name)
	case "int", "integer", "int64", "bigint":
		return fmt.Sprintf(`gorm:"default:0;comment:%s"`, name)
	case "bool", "boolean":
		return fmt.Sprintf(`gorm:"default:false;comment:%s"`, name)
	default:
		return fmt.Sprintf(`gorm:"size:255;comment:%s"`, name)
	}
}

func ucFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func lcFirst(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

func (g *Generator) Generate() error {
	templates := map[string]string{
		filepath.Join(g.OutputDir, "model", g.LowerName+".go"):      modelTpl,
		filepath.Join(g.OutputDir, "repository", g.LowerName+".go"): repoTpl,
		filepath.Join(g.OutputDir, "service", g.LowerName+".go"):    serviceTpl,
		filepath.Join(g.OutputDir, "api", g.LowerName+".go"):        apiTpl,
	}

	for path, tplStr := range templates {
		if err := g.writeTemplate(path, tplStr); err != nil {
			return fmt.Errorf("failed to generate %s: %w", path, err)
		}
		fmt.Printf("   ✓ %s\n", path)
	}

	// 生成前端页面
	pagePath := filepath.Join(g.OutputDir, "..", "web", "src", "pages", g.LowerName, "index.tsx")
	if err := g.writeTemplate(pagePath, pageTpl); err != nil {
		return fmt.Errorf("failed to generate frontend page: %w", err)
	}
	fmt.Printf("   ✓ %s\n", pagePath)

	return nil
}

func (g *Generator) writeTemplate(path, tplStr string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmpl, err := template.New("gen").Parse(tplStr)
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return tmpl.Execute(f, g)
}

// ===== 模板定义 =====

var modelTpl = `package model

import "gorm.io/gorm"

// {{.Name}} 自动生成模型
type {{.Name}} struct {
	gorm.Model
{{- range .Fields}}
	{{.Name}} {{.GoType}} ` + "`" + `json:"{{.JSONName}}" {{.GormTag}}` + "`" + `
{{- end}}
}

func ({{.Name}}) TableName() string { return "{{.Table}}" }
`

var repoTpl = `package repository

import (
	"admin-server/global"
	"admin-server/model"
)

type {{.Name}}Repository struct{}

func New{{.Name}}Repository() *{{.Name}}Repository { return &{{.Name}}Repository{} }

func (r *{{.Name}}Repository) List(page, pageSize int, keyword string) ([]model.{{.Name}}, int64, error) {
	var list []model.{{.Name}}
	var total int64
	db := global.DB.Model(&model.{{.Name}}{})
	if keyword != "" {
		db = db.Where("1=1") // 按需添加搜索条件
	}
	db.Count(&total)
	err := db.Offset((page - 1) * pageSize).Limit(pageSize).Order("created_at DESC").Find(&list).Error
	return list, total, err
}

func (r *{{.Name}}Repository) GetByID(id uint) (*model.{{.Name}}, error) {
	var item model.{{.Name}}
	err := global.DB.First(&item, id).Error
	return &item, err
}

func (r *{{.Name}}Repository) Create(item *model.{{.Name}}) error {
	return global.DB.Create(item).Error
}

func (r *{{.Name}}Repository) Update(id uint, item *model.{{.Name}}) error {
	return global.DB.Where("id = ?", id).Updates(item).Error
}

func (r *{{.Name}}Repository) Delete(id uint) error {
	return global.DB.Delete(&model.{{.Name}}{}, id).Error
}
`

var serviceTpl = `package service

import (
	"admin-server/model"
	"admin-server/repository"
)

type {{.Name}}Service struct {
	repo *repository.{{.Name}}Repository
}

func New{{.Name}}Service() *{{.Name}}Service {
	return &{{.Name}}Service{repo: repository.New{{.Name}}Repository()}
}

func (s *{{.Name}}Service) List(page, pageSize int, keyword string) ([]model.{{.Name}}, int64, error) {
	return s.repo.List(page, pageSize, keyword)
}

func (s *{{.Name}}Service) GetByID(id uint) (*model.{{.Name}}, error) {
	return s.repo.GetByID(id)
}

func (s *{{.Name}}Service) Create(item *model.{{.Name}}) error {
	return s.repo.Create(item)
}

func (s *{{.Name}}Service) Update(id uint, item *model.{{.Name}}) error {
	return s.repo.Update(id, item)
}

func (s *{{.Name}}Service) Delete(id uint) error {
	return s.repo.Delete(id)
}
`

var apiTpl = `package api

import (
	"net/http"

	"admin-server/common"
	"admin-server/model"
	"admin-server/service"

	"github.com/gin-gonic/gin"
)

type {{.Name}}API struct {
	svc *service.{{.Name}}Service
}

func New{{.Name}}API() *{{.Name}}API {
	return &{{.Name}}API{svc: service.New{{.Name}}Service()}
}

func (a *{{.Name}}API) List(c *gin.Context) {
	page, pageSize := common.GetPage(c)
	keyword := c.Query("keyword")
	list, total, err := a.svc.List(page, pageSize, keyword)
	if err != nil {
		common.Fail(c, http.StatusInternalServerError, "查询失败")
		return
	}
	common.OkWithPage(c, list, total, page, pageSize)
}

func (a *{{.Name}}API) GetByID(c *gin.Context) {
	id := common.GetID(c)
	item, err := a.svc.GetByID(id)
	if err != nil {
		common.Fail(c, common.CodeNotFound, "记录不存在")
		return
	}
	common.OkWithData(c, item)
}

func (a *{{.Name}}API) Create(c *gin.Context) {
	var item model.{{.Name}}
	if err := c.ShouldBindJSON(&item); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := a.svc.Create(&item); err != nil {
		common.Fail(c, http.StatusInternalServerError, "创建失败")
		return
	}
	common.OkWithData(c, item)
}

func (a *{{.Name}}API) Update(c *gin.Context) {
	id := common.GetID(c)
	var item model.{{.Name}}
	if err := c.ShouldBindJSON(&item); err != nil {
		common.Fail(c, common.CodeInvalidParam, "参数错误")
		return
	}
	if err := a.svc.Update(id, &item); err != nil {
		common.Fail(c, http.StatusInternalServerError, "更新失败")
		return
	}
	common.Ok(c)
}

func (a *{{.Name}}API) Delete(c *gin.Context) {
	id := common.GetID(c)
	if err := a.svc.Delete(id); err != nil {
		common.Fail(c, http.StatusInternalServerError, "删除失败")
		return
	}
	common.Ok(c)
}
`

var pageTpl = `import { useState, useEffect } from 'react';
import {
  Table, Button, Input, Space, Modal, Form, Message, Popconfirm, Card, Typography
} from '@arco-design/web-react';
import { IconPlus, IconSearch, IconRefresh, IconEdit, IconDelete } from '@arco-design/web-react/icon';
import request from '../../api/request';

const FormItem = Form.Item;

export default function {{.Name}}Management() {
  const [data, setData] = useState<any[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [loading, setLoading] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [modalVisible, setModalVisible] = useState(false);
  const [editing, setEditing] = useState<any>(null);
  const [form] = Form.useForm();

  const fetchData = async () => {
    setLoading(true);
    try {
      const res: any = await request.get('/{{.Table}}', { params: { page, pageSize, keyword } });
      setData(res.data.list || []);
      setTotal(res.data.total || 0);
    } catch (e) {} finally { setLoading(false); }
  };

  useEffect(() => { fetchData(); }, [page, pageSize]);

  const handleCreate = () => { setEditing(null); form.resetFields(); setModalVisible(true); };
  const handleEdit = (record: any) => { setEditing(record); form.setFieldsValue(record); setModalVisible(true); };

  const handleDelete = async (id: number) => {
    try { await request.delete(` + "`" + `/{{.Table}}/${id}` + "`" + `); Message.success('删除成功'); fetchData(); } catch (e) {}
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validate();
      if (editing) { await request.put(` + "`" + `/{{.Table}}/${editing.id}` + "`" + `, values); Message.success('更新成功'); }
      else { await request.post('/{{.Table}}', values); Message.success('创建成功'); }
      setModalVisible(false); fetchData();
    } catch (e) {}
  };

  const columns = [
    { title: 'ID', dataIndex: 'id', width: 80 },
{{- range .Fields}}
    { title: '{{.Name}}', dataIndex: '{{.JSONName}}', width: 160 },
{{- end}}
    {
      title: '操作', width: 160,
      render: (_: any, record: any) => (
        <Space>
          <Button type="text" size="small" icon={<IconEdit />} onClick={() => handleEdit(record)}>编辑</Button>
          <Popconfirm title="确定删除？" onOk={() => handleDelete(record.id)}>
            <Button type="text" size="small" status="danger" icon={<IconDelete />}>删除</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  return (
    <Card
      title={<Typography.Title heading={6} style={{ margin: 0 }}>{{.Name}}管理</Typography.Title>}
      extra={<Button type="primary" icon={<IconPlus />} onClick={handleCreate}>新增</Button>}
    >
      <Space direction="vertical" size="medium" style={{ width: '100%' }}>
        <Space>
          <Input prefix={<IconSearch />} placeholder="搜索..." value={keyword} onChange={setKeyword}
            onPressEnter={fetchData} style={{ width: 240 }} allowClear />
          <Button icon={<IconSearch />} type="primary" onClick={fetchData}>搜索</Button>
          <Button icon={<IconRefresh />} onClick={() => { setKeyword(''); fetchData(); }}>重置</Button>
        </Space>
        <Table columns={columns} data={data} loading={loading} rowKey="id" border={false} stripe
          pagination={{ current: page, pageSize, total, showTotal: true, sizeCanChange: true,
            onChange: (p: number, ps: number) => { setPage(p); setPageSize(ps); }}} />
      </Space>
      <Modal title={editing ? '编辑' : '新增'} visible={modalVisible}
        onOk={handleSubmit} onCancel={() => setModalVisible(false)} style={{ width: 520 }}>
        <Form form={form} layout="vertical">
{{- range .Fields}}
          <FormItem label="{{.Name}}" field="{{.JSONName}}"><Input placeholder="请输入{{.Name}}" /></FormItem>
{{- end}}
        </Form>
      </Modal>
    </Card>
  );
}
`
