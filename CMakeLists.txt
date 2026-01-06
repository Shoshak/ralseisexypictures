cmake_minimum_required(VERSION 4.0)
project(ralseisexypictures)

set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
set(BUILD_SHARED_LIBS OFF CACHE BOOL "" FORCE)
set(RAYLIB_BUILD_SHARED_LIBS OFF CACHE BOOL "" FORCE)
set(RAYLIB_BUILD_EXAMPLES OFF CACHE BOOL "" FORCE)
set(RAYLIB_BUILD_GAMES OFF CACHE BOOL "" FORCE)

find_package(OpenSSL REQUIRED)

include(FetchContent)
FetchContent_Declare(
    raylib
    GIT_REPOSITORY https://github.com/raysan5/raylib.git
    GIT_TAG 5.5
    GIT_SHALLOW 1
)
FetchContent_MakeAvailable(raylib)

add_executable(${PROJECT_NAME} main.cpp)
target_link_options(${PROJECT_NAME} PRIVATE
        -static-libgcc
        -static-libstdc++)
target_link_libraries(${PROJECT_NAME} PRIVATE
    raylib
    OpenSSL::SSL
    OpenSSL::Crypto
)
