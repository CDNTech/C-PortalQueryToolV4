#BUILD_TIMESTAMP=$(date -u '+%Y-%m-%dT%H:%M:%S')
#LDFLAGS="-X 'main.compileDate=${BUILD_TIMESTAMP}'"
go build -ldflags="-X main.compileDate=$(date -u '+%Y-%m-%dT%H:%M:%S')"
echo $(date -u '+%Y-%m-%dT%H:%M:%S') > builddate.txt
pause