CMAKE_MINIMUM_REQUIRED(VERSION 3.14)
PROJECT(diy-database)

# GoogleTest requires at least C++17
SET(CMAKE_CXX_STANDARD 17)
SET(CMAKE_CXX_STANDARD_REQUIRED ON)

INCLUDE(FetchContent)
FetchContent_Declare(
  googletest
  URL https://github.com/google/googletest/archive/03597a01ee50ed33e9dfd640b249b4be3799d395.zip
  DOWNLOAD_EXTRACT_TIMESTAMP TRUE
)
# For Windows: Prevent overriding the parent project's compiler/linker settings
SET(gtest_force_shared_crt ON CACHE BOOL "" FORCE)
FetchContent_MakeAvailable(googletest)

# app
ADD_EXECUTABLE(
  app
  main.cpp
)

ENABLE_TESTING()

# testing
ADD_EXECUTABLE(
  testing
  main_test.cpp
)
TARGET_LINK_LIBRARIES(
  testing
  GTest::gtest_main
)

include(GoogleTest)
gtest_discover_tests(testing)
