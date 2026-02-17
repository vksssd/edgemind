cmake_minimum_required(VERSION 3.10)
project(EdgeMindChatbot)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Set source directory (parent of build_chatbot)
set(SRC_DIR ${CMAKE_CURRENT_SOURCE_DIR}/..)

# Include directories
include_directories(${SRC_DIR}/include)

# Source files
set(SOURCES
    ${SRC_DIR}/src/simple_chatbot.cpp
    ${SRC_DIR}/src/paged_attention.cpp
    ${SRC_DIR}/src/batch_scheduler.cpp
    ${SRC_DIR}/src/speculative_decoder.cpp
    ${SRC_DIR}/src/model_loader.cpp
)

# Create executable
add_executable(edgemind_chatbot ${SOURCES})

# Link libraries
find_package(Threads REQUIRED)
target_link_libraries(edgemind_chatbot Threads::Threads)

# OpenSSL for checksums
find_package(OpenSSL REQUIRED)
target_link_libraries(edgemind_chatbot OpenSSL::SSL OpenSSL::Crypto)

# Install target
install(TARGETS edgemind_chatbot DESTINATION bin)
