cmake_minimum_required(VERSION 3.10)
project(SpeculativeDecoderTest)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Include directories
include_directories(../include)

# Find OpenSSL for checksum computation (try Homebrew path on macOS)
if(APPLE)
    set(OPENSSL_ROOT_DIR /opt/homebrew/opt/openssl@3)
endif()
find_package(OpenSSL REQUIRED)

# Source files
set(SOURCES
    ../src/speculative_decoder.cpp
    ../src/model_loader.cpp
    ../test_speculative_decoder.cpp
)

# Create test executable
add_executable(test_speculative_decoder ${SOURCES})

# Link OpenSSL
target_link_libraries(test_speculative_decoder OpenSSL::SSL OpenSSL::Crypto)

# Enable testing
enable_testing()
add_test(NAME SpeculativeDecoderTest COMMAND test_speculative_decoder)
