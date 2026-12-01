package redisx

import (
	"context"
	"net"
	"strings"

	"github.com/redis/go-redis/v9"
)

// 支持多个 key 的命令
var multiKeyCmds = map[string]bool{
	"DEL":    true,
	"MGET":   true,
	"EXISTS": true,
	"UNLINK": true,
	"TOUCH":  true,
}

// 多 key + value 的命令
var multiKeyValueCmds = map[string]bool{
	"MSET": true,
}

// 不添加前缀的命令。
// go-redis 的 Subscribe/PSubscribe 走的是 PubSub 连接，不经过 ProcessHook，
// 无法给订阅的频道加上前缀；若只给 PUBLISH 加前缀会导致发布和订阅的频道不一致，
// 因此 pub/sub 相关命令统一不加前缀。
var noPrefixCmds = map[string]bool{
	"PUBLISH":      true,
	"SPUBLISH":     true,
	"SUBSCRIBE":    true,
	"UNSUBSCRIBE":  true,
	"PSUBSCRIBE":   true,
	"PUNSUBSCRIBE": true,
	"SSUBSCRIBE":   true,
	"SUNSUBSCRIBE": true,
	"PUBSUB":       true,
}

// 统一处理 key 前缀
func (h *prefixHook) addPrefix(cmd redis.Cmder) {
	if len(cmd.Args()) < 2 {
		return
	}

	cmdName := strings.ToUpper(cmd.Args()[0].(string))

	// 不需要加前缀的命令（如 pub/sub）
	if noPrefixCmds[cmdName] {
		return
	}

	// 处理多个 key 的命令
	if multiKeyCmds[cmdName] {
		for i := 1; i < len(cmd.Args()); i++ {
			if key, ok := cmd.Args()[i].(string); ok {
				cmd.Args()[i] = h.Prefix + key
			}
		}
		return
	}

	// 处理 key-value 组合的命令（MSET key1 val1 key2 val2）
	if multiKeyValueCmds[cmdName] {
		for i := 1; i < len(cmd.Args()); i += 2 {
			if key, ok := cmd.Args()[i].(string); ok {
				cmd.Args()[i] = h.Prefix + key
			}
		}
		return
	}

	// 默认 key 在第二个参数
	if key, ok := cmd.Args()[1].(string); ok {
		cmd.Args()[1] = h.Prefix + key
	}
}

type prefixHook struct {
	Prefix string
}

func (h *prefixHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		return next(ctx, network, addr)
	}
}

func (h *prefixHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		h.addPrefix(cmd)
		return next(ctx, cmd) // 继续执行命令
	}
}

func (h *prefixHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		// 修改所有 Pipeline 里的 Key
		for _, cmd := range cmds {
			h.addPrefix(cmd)
		}
		return next(ctx, cmds)
	}
}
