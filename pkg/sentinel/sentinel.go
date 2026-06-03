// Package sentinel 封装 Sentinel 限流初始化。
package sentinel

import (
	"github.com/alibaba/sentinel-golang/api"
	"github.com/alibaba/sentinel-golang/core/flow"
)

// Init 初始化 Sentinel 并加载默认限流规则。
// rules 为可选自定义规则，未传则不加载。
func Init(rules ...*flow.Rule) error {
	if err := api.InitDefault(); err != nil {
		return err
	}
	if len(rules) > 0 {
		if _, err := flow.LoadRules(rules); err != nil {
			return err
		}
	}
	return nil
}
