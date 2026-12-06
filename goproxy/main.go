package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/goproxy/goproxy"
)

func main() {
	cacheDir := flag.String("cache", "", "cache directory")
	gobin := flag.String("gobin", "", "go binary path")
	address := flag.String("address", ":5200", "listen address, default is :5200")
	flag.Parse()

	fetcher := &goproxy.GoFetcher{
		Env: os.Environ(),
	}
	h := &goproxy.Goproxy{
		Fetcher: fetcher,
	}

	if cacheDir != nil && *cacheDir != "" {
		h.Cacher = goproxy.DirCacher(*cacheDir)
		log.Default().Printf("cache directory set to %s\n", *cacheDir)
	} else {
		log.Default().Printf("cache directory not set, suggest pass --cache /xx/xx to enable cache\n")
	}
	if gobin != nil && *gobin != "" {
		fetcher.GoBin = *gobin
		log.Default().Printf("go bin set to %s\n", *gobin)
	} else {
		log.Default().Printf("go bin not set, suggest pass --gobin /xxx/xxx/go/bin to special if error\n")
	}

	gosumdb := os.Getenv("GOSUMDB")
	if gosumdb == "" {
		gosumdb = "sum.golang.org"
		fetcher.Env = append(fetcher.Env, "GOSUMDB="+gosumdb)
	}
	gosumdb = strings.TrimPrefix(gosumdb, "https://")
	gosumdb = strings.TrimPrefix(gosumdb, "http://")
	log.Default().Printf("GOSUMDB set to %s\n", gosumdb)
	h.ProxiedSumDBs = []string{gosumdb}

	goproxyEnv := os.Getenv("GOPROXY")
	if goproxyEnv == "" {
		goproxyEnv = "https://proxy.golang.org,direct"
		fetcher.Env = append(fetcher.Env, "GOPROXY="+goproxyEnv)
	}
	log.Default().Printf("GOPROXY set to %s\n", goproxyEnv)

	if address == nil || *address == "" {
		log.Fatal(http.ListenAndServe(":5200", h))
	}
	log.Fatal(http.ListenAndServe(*address, h))
}
