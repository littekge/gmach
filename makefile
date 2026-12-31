standard_test:
	go test ./...

race_test:
	go test -race -count=100 ./...

test: race_test standard_test
