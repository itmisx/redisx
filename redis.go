package redisx

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// Redis 配置项
type Config struct {
	Addrs        []string `mapstructure:"addrs"`          // 连接地址。多个为集群
	MasterName   string   `mapstructure:"master_name"`    // 主节点名称，用于哨兵模式
	Password     string   `mapstructure:"password"`       // 密码
	DB           int      `mapstructure:"db"`             // 默认连接的数据库，仅支持单机模式
	MinIdleConns int      `mapstructure:"min_idle_conns"` // 最小空闲连接
	MaxIdleConns int      `mapstructure:"max_idle_conns"` // 最大空闲连接
	IdleTimeout  int      `mapstructure:"idle_timeout"`   // 空闲时间
	PoolSize     int      `mapstructure:"pool_size"`      // 连接池大小
	MaxConnAge   int      `mapstructure:"max_conn_age"`   // 连接最大可用时间
	Prefix       string   `mapstructure:"prefix"`         // 键前缀
}

// New 新建redis实例
func New(conf Config) redis.UniversalClient {
	// 默认连接池数量为10
	if conf.PoolSize == 0 {
		conf.PoolSize = 10
	}
	// 最小闲置链接
	if conf.MinIdleConns == 0 {
		conf.MinIdleConns = 5
	}
	// 最大闲置链接
	if conf.MaxIdleConns == 0 {
		conf.MaxIdleConns = 10
	}
	// 空闲超时时间，过期关闭空闲连接
	if conf.IdleTimeout == 0 || conf.IdleTimeout > 1800 {
		conf.IdleTimeout = 300
	}
	// 连接的生命周期为300秒
	if conf.MaxConnAge == 0 || conf.MaxConnAge > 3600 {
		conf.MaxConnAge = 300
	}
	for {
		rdb := redis.NewUniversalClient(&redis.UniversalOptions{
			Addrs:           conf.Addrs,
			MasterName:      conf.MasterName,
			Password:        conf.Password,
			DB:              conf.DB,
			MinIdleConns:    conf.MinIdleConns,
			MaxIdleConns:    conf.MaxIdleConns,
			ConnMaxIdleTime: time.Second * time.Duration(conf.IdleTimeout),
			PoolSize:        conf.PoolSize,
			ConnMaxLifetime: time.Second * time.Duration(conf.MaxConnAge),
			DialTimeout:     time.Second * 5,
		})
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		res, err := rdb.Ping(ctx).Result()
		cancel()
		if strings.ToLower(res) != "pong" || err != nil {
			log.Println("redis connection failed,retry...")
			time.Sleep(time.Second * 5)
		} else {
			if conf.Prefix != "" {
				rdb.AddHook(&prefixHook{Prefix: conf.Prefix})
			}
			return rdb
		}
	}
}
