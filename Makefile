CXXFLAGS = -std=c++20 -O2 -Wall -Wextra -Wpedantic -pthread
.PHONY: all test bench dotnet race-test
all: build/lab-cpp build/lab-go
build:
	mkdir -p build
build/lab-cpp: $(wildcard cpp/*.cpp cpp/*.h) | build
	$(CXX) $(CXXFLAGS) cpp/*.cpp -o $@
build/lab-go: $(wildcard go/*.go) go/go.mod | build
	cd go && go build -o ../$@ .
build/librace.so: cpp/race.cpp cpp/tasks.h | build
	$(CXX) $(CXXFLAGS) -fPIC -shared cpp/race.cpp -o $@
test: all
	cd go && go vet ./... && go test ./...
	sh tests/check.sh
race-test:
	cd go && go test -race ./...
bench: all
	./build/lab-cpp 1.1
	./build/lab-go 1.1
dotnet: build/librace.so
	LD_LIBRARY_PATH="$(CURDIR)/build:$$LD_LIBRARY_PATH" dotnet run --project bench -c Release
