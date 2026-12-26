.PHONY: build run test

build:
	cmake -S . -B build

run: build
	cmake --build build --target app
	cd build && ./app

test: build
	cmake --build build --target testing
	cd build && ctest


