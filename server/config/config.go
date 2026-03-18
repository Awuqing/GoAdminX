package config

import (
	"fmt"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Casbin   CasbinConfig   `mapstructure:"casbin"`
	Log      LogConfig      `mapstructure:"log"`
	Storage  StorageConfig  `mapstructure:"storage"`
	GRPC     GRPCConfig     `mapstructure:"grpc"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

// DatabaseConfig 支持多数据库驱动: mysql / postgres / sqlite / dm / kingbase
type DatabaseConfig struct {
	Driver          string `mapstructure:"driver"` // mysql, postgres, sqlite, dm, kingbase
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	Charset         string `mapstructure:"charset"`
	SSLMode         string `mapstructure:"sslmode"`          // postgres sslmode
	DBPath          string `mapstructure:"dbpath"`            // sqlite 文件路径
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // 连接最大存活时间(秒)
	ConnMaxIdleTime int    `mapstructure:"conn_max_idle_time"` // 空闲连接最大存活时间(秒)
}

func (d *DatabaseConfig) DSN() string {
	switch d.Driver {
	case "postgres", "kingbase":
		sslmode := d.SSLMode
		if sslmode == "" {
			sslmode = "disable"
		}
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			d.Host, d.Port, d.Username, d.Password, d.DBName, sslmode)
	case "sqlite":
		if d.DBPath != "" {
			return d.DBPath
		}
		return "admin.db"
	case "dm":
		return fmt.Sprintf("dm://%s:%s@%s:%d?schema=%s",
			d.Username, d.Password, d.Host, d.Port, d.DBName)
	default: // mysql
		charset := d.Charset
		if charset == "" {
			charset = "utf8mb4"
		}
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
			d.Username, d.Password, d.Host, d.Port, d.DBName, charset)
	}
}

// RedisConfig 支持单机/哨兵/集群模式
type RedisConfig struct {
	Mode       string   `mapstructure:"mode"`        // standalone, sentinel, cluster
	Host       string   `mapstructure:"host"`
	Port       int      `mapstructure:"port"`
	Password   string   `mapstructure:"password"`
	DB         int      `mapstructure:"db"`
	Addrs      []string `mapstructure:"addrs"`        // 集群/哨兵地址列表
	MasterName string   `mapstructure:"master_name"`  // 哨兵 master 名称
	PoolSize   int      `mapstructure:"pool_size"`
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	Secret  string `mapstructure:"secret"`
	Expires int64  `mapstructure:"expires"`
	Issuer  string `mapstructure:"issuer"`
}

type CasbinConfig struct {
	ModelPath string `mapstructure:"model_path"`
}

type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Directory  string `mapstructure:"directory"`
	MaxSize    int    `mapstructure:"max_size"`    // 单个文件最大大小(MB)
	MaxBackups int    `mapstructure:"max_backups"` // 保留旧文件个数
	MaxAge     int    `mapstructure:"max_age"`     // 保留天数
	Compress   bool   `mapstructure:"compress"`    // 是否压缩
}

// StorageConfig 统一存储配置
type StorageConfig struct {
	Type       string       `mapstructure:"type"` // local, s3, oss, cos, qiniu, webdav
	Local      LocalConfig  `mapstructure:"local"`
	S3         S3Config     `mapstructure:"s3"`
	OSS        OSSConfig    `mapstructure:"oss"`
	COS        COSConfig    `mapstructure:"cos"`
	Qiniu      QiniuConfig  `mapstructure:"qiniu"`
	WebDAV     WebDAVConfig `mapstructure:"webdav"`
}

type LocalConfig struct {
	BasePath string `mapstructure:"base_path"`
	BaseURL  string `mapstructure:"base_url"`
}

type S3Config struct {
	Endpoint  string `mapstructure:"endpoint"`
	Bucket    string `mapstructure:"bucket"`
	Region    string `mapstructure:"region"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	UseSSL    bool   `mapstructure:"use_ssl"`
}

type OSSConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	Bucket    string `mapstructure:"bucket"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
}

type COSConfig struct {
	BucketURL string `mapstructure:"bucket_url"` // https://<bucket>.cos.<region>.myqcloud.com
	Region    string `mapstructure:"region"`
	SecretID  string `mapstructure:"secret_id"`
	SecretKey string `mapstructure:"secret_key"`
}

type QiniuConfig struct {
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	Domain    string `mapstructure:"domain"` // CDN 域名
	Zone      string `mapstructure:"zone"`   // huadong, huabei, huanan, beimei, xinjiapo
}

type WebDAVConfig struct {
	URL      string `mapstructure:"url"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	BasePath string `mapstructure:"base_path"`
}

type GRPCConfig struct {
	Port    int  `mapstructure:"port"`
	Enabled bool `mapstructure:"enabled"`
}

// LoadConfig 从配置文件加载配置
func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./server")

	// 设置默认值
	viper.SetDefault("database.driver", "mysql")
	viper.SetDefault("database.charset", "utf8mb4")
	viper.SetDefault("database.conn_max_lifetime", 3600)
	viper.SetDefault("database.conn_max_idle_time", 600)
	viper.SetDefault("redis.mode", "standalone")
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("log.max_size", 100)
	viper.SetDefault("log.max_backups", 5)
	viper.SetDefault("log.max_age", 30)
	viper.SetDefault("log.compress", false)
	viper.SetDefault("storage.type", "local")
	viper.SetDefault("storage.local.base_path", "uploads")
	viper.SetDefault("storage.local.base_url", "/uploads")
	viper.SetDefault("grpc.port", 9090)
	viper.SetDefault("grpc.enabled", false)

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}
