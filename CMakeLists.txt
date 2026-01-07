cmake_minimum_required(VERSION 3.14)
project(ralseisexypictures)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_C_STANDARD 11)

find_package(glfw3 CONFIG REQUIRED)
find_package(OpenSSL CONFIG REQUIRED)
find_package(raylib CONFIG REQUIRED)

add_executable(${PROJECT_NAME} src/main.cpp)
target_link_libraries(${PROJECT_NAME} PRIVATE
    raylib
    glfw
    OpenSSL::SSL
    OpenSSL::Crypto
)
