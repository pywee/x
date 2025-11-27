intel:
	GOOS=darwin go build  -o xwifi *.go

# m1
arm64:
	GOOS=darwin GOARCH=arm64 go build -o xwifi *.go

# nohup caffeinate -i -u xwifi > output.log 2>&1 &