package config

import "flag"

type Config struct{ Addr string }

func Parse() Config {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	return Config{Addr: *addr}
}
