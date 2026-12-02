package icp

import (
	"context"
	"errors"

	"github.com/itrs-group/cordial/pkg/config"
	"github.com/itrs-group/cordial/pkg/rest"
)

// LoginRequest type
//
// https://icp-api.itrsgroup.com/v2.0/Help/Api/POST-api-login
type LoginRequest struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
}

// Login sends a login request to the http endpoint and returns a token
// or an error. ctx limits the time taken, as the rest client has no
// timeout of its own.
func Login(ctx context.Context, username string, password config.Secret, options ...rest.Option) (icp *ICP, err error) {
	creds := &LoginRequest{
		Username: username,
		Password: string(password),
	}
	icp = New(options...)
	var token string
	_, err = icp.Post(ctx, LoginEndpoint, creds, &token)
	if err != nil {
		return
	}
	if token == "" {
		return icp, errors.New("login did not return a token")
	}
	icp.token = token
	icp.SetAuth("Authorization", "SUMERIAN "+token)
	return
}
