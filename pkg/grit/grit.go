package grit

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	gritrequester "github.com/not-empty/grit-requester"
)

type Client interface {
	Request(ctx context.Context, domainName string, method string, path string, body any, target any) (json.RawMessage, error)
}

type gritClient struct {
	requester *gritrequester.RequesterObj
}

func NewRequester(ctx context.Context) (Client, error) {
	servicesEnv := os.Getenv("GRIT_SERVICES")
	services := strings.Split(servicesEnv, ",")

	conf := gritrequester.StaticConfig{}

	for _, s := range services {
		name := strings.TrimSpace(s)
		if name == "" {
			continue
		}

		upperName := strings.ToUpper(name)
		msConf := gritrequester.MSAuthConf{
			BaseUrl: os.Getenv("GRIT_URL_" + upperName),
			Token:   os.Getenv("GRIT_TOKEN_" + upperName),
			Secret:  os.Getenv("GRIT_SECRET_" + upperName),
			Context: os.Getenv("GRIT_CONTEXT_" + upperName),
		}

		if msConf.BaseUrl != "" {
			conf.Set(name, msConf)
		}
	}

	return &gritClient{
		requester: gritrequester.NewRequestObj(conf),
	}, nil
}

func (c *gritClient) Request(ctx context.Context, domainName string, method string, path string, body any, target any) (json.RawMessage, error) {
	msName := os.Getenv("GRIT_SERVICE_" + strings.ToUpper(domainName))
	if msName == "" {
		msName = domainName
	}

	msReq := gritrequester.MsRequest{
		Method: method,
		Path:   path,
		Body:   body,
		MSName: msName,
	}

	res, err := gritrequester.DoMsRequest[json.RawMessage](ctx, c.requester, msReq, true)
	if err != nil {
		errorMessage := strings.ReplaceAll(err.Error(), "%!s(<nil>)", "empty body")
		if len(res.Data) > 0 {
			return res.Data, fmt.Errorf("[%s %s] %s", method, path, errorMessage)
		}
		return res.Data, fmt.Errorf("[%s %s] %s", method, path, errorMessage)
	}

	if target != nil && len(res.Data) > 0 {
		err = json.Unmarshal(res.Data, target)
		return res.Data, err
	}

	return res.Data, nil
}
