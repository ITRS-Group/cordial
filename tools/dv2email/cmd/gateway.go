/*
Copyright © 2023 ITRS Group

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.

You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cmd

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/geneos/commands"
)

// the time allowed for all of the requests to the Gateway, if not set
const defaultGatewayTimeout = 60 * time.Second

// gatewayContext returns a context, derived from parent, that is
// cancelled after the time allowed for all of the Gateway requests,
// which is set with `gateway.timeout`. If it is zero or negative there
// is no limit.
func gatewayContext(parent context.Context, cf *config.Config) (context.Context, context.CancelFunc) {
	timeout := config.Get[time.Duration](cf, cf.Join("gateway", "timeout"), config.DefaultValue(defaultGatewayTimeout))
	if timeout <= 0 {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, timeout)
}

func dialGateway(ctx context.Context, cf *config.Config) (gw *commands.Connection, err error) {
	var password config.Secret

	u := &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("%s:%d", config.Get[string](cf, cf.Join("gateway", "host")), config.Get[uint16](cf, cf.Join("gateway", "port"))),
	}

	if config.Get[bool](cf, cf.Join("gateway", "use-tls")) {
		u.Scheme = "https"
	}

	username := config.Get[string](cf, cf.Join("gateway", "username"))
	gateway := config.Get[string](cf, cf.Join("gateway", "name"))

	if username != "" {
		password = config.Get[config.Secret](cf, cf.Join("gateway", "password"))
		defer clear(password)
	}

	if username == "" {
		var creds *config.Config
		if gateway != "" {
			creds = config.FindCreds("gateway:"+gateway, config.AppName("geneos"))
		} else {
			creds = config.FindCreds("gateway", config.AppName("geneos"))
		}
		if creds != nil {
			username = config.Get[string](creds, "username")
			password = config.Get[config.Secret](creds, "password")
			defer clear(password)
		}
	}

	return commands.DialGateway(ctx, u,
		commands.SetBasicAuth(username, password),
		commands.AllowInsecureCertificates(config.Get[bool](cf, "gateway.allow-insecure")),
	)
}
