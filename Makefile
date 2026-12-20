HOST := uber@195.63.133.165

.PHONY: build deploy

build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o blog .

deploy: build
	scp ./blog $(HOST):~/blog.new
	ssh $(HOST) 'mv ~/blog.new ~/blog && systemctl --user restart blog'
