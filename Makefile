test:
	@go clean -testcache && go test -race -v ./...

cov:
	@go test -coverprofile=coverage.out ./... && go tool cover -html=coverage.out
