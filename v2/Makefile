.PHONY: build run test

# simple clang first later maybe migrate to cmake
build:
	clang++ ./main.cpp -o ./build/app

run: build
	./build/app

test:
	cmake -S . -B build
	cmake --build build --target testing
	cd build && ctest
