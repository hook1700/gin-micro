// Package consul 封装服务注册到 Consul 的能力。
package consul

import (
	"fmt"

	"github.com/hashicorp/consul/api"
)

// Register 向 Consul 注册一个服务实例。
func Register(serviceName, host string, port int) error {
	client, err := api.NewClient(api.DefaultConfig())
	if err != nil {
		return err
	}
	return client.Agent().ServiceRegister(&api.AgentServiceRegistration{
		Name:    serviceName,
		ID:      fmt.Sprintf("%s-%s-%d", serviceName, host, port),
		Address: host,
		Port:    port,
		Check: &api.AgentServiceCheck{
			HTTP:                           fmt.Sprintf("http://%s:%d/health", host, port),
			Interval:                       "10s",
			Timeout:                        "3s",
			DeregisterCriticalServiceAfter: "1m",
		},
	})
}

// Deregister 从 Consul 注销服务。
func Deregister(serviceName, host string, port int) error {
	client, err := api.NewClient(api.DefaultConfig())
	if err != nil {
		return err
	}
	id := fmt.Sprintf("%s-%s-%d", serviceName, host, port)
	return client.Agent().ServiceDeregister(id)
}
