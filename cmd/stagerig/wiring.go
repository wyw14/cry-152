package main

import (
	"github.com/wyw14/cry-152/internal/api"
	"github.com/wyw14/cry-152/internal/service"
	"net/http"
)

func buildHandler(runtime *service.Runtime) http.Handler { return api.NewServer(runtime).Router() }
