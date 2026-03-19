package cmd

import (
	dummyRepository "go-skeleton/internal/repositories/dummy"
	//{{codeGen5}}
	"go-skeleton/pkg/config"
	"go-skeleton/pkg/idCreator"
	"go-skeleton/pkg/grit"
	"go-skeleton/pkg/logger"
	"go-skeleton/pkg/registry"
	"go-skeleton/pkg/validator"
	"context"
)

var (
	Reg       *registry.Registry
	ApiPrefix string
)

func Setup() {
	conf := config.NewConfig()
	err := conf.LoadEnvs()
	if err != nil {
		panic(err)
	}

	ApiPrefix = conf.ReadConfig("API_PREFIX")

	l := logger.NewLogger(
		conf.ReadConfig("ENVIRONMENT"),
		conf.ReadConfig("APP"),
		conf.ReadConfig("VERSION"),
	)

	l.Boot()

	idC := idCreator.NewIdCreator()
	val := validator.NewValidator()

	val.Boot()

	gritClient, err := grit.NewRequester(context.Background())
	if err != nil {
		panic(err)
	}

	Reg = registry.NewRegistry()
	Reg.Provide("logger", l)
	Reg.Provide("validator", val)
	Reg.Provide("config", conf)
	Reg.Provide("idCreator", idC)
	Reg.Provide("grit", gritClient)

	Reg.Provide("dummyRepository", dummyRepository.NewDummyRepository(gritClient, l))
	//{{codeGen6}}
}
