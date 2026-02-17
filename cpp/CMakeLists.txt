cmake_minimum_required(VERSION 3.20)
project(edgemind_llm_engine VERSION 1.0.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

# Build options
option(BUILD_SHARED_LIBS "Build shared libraries" OFF)
option(ENABLE_NEON "Enable ARM NEON optimizations" ON)

# Find dependencies
find_package(Threads REQUIRED)
find_package(Protobuf REQUIRED)
find_package(gRPC CONFIG REQUIRED)
find_package(OpenSSL REQUIRED)

# llama.cpp integration
set(LLAMA_CPP_DIR "${CMAKE_CURRENT_SOURCE_DIR}/third_party/llama.cpp")
if(NOT EXISTS "${LLAMA_CPP_DIR}")
    message(STATUS "llama.cpp not found, will need to be cloned")
endif()

# Add llama.cpp as subdirectory if available
if(EXISTS "${LLAMA_CPP_DIR}/CMakeLists.txt")
    add_subdirectory(${LLAMA_CPP_DIR} EXCLUDE_FROM_ALL)
endif()

# Compiler flags
if(CMAKE_SYSTEM_PROCESSOR MATCHES "aarch64")
    if(ENABLE_NEON)
        add_compile_options(-march=armv8-a+simd)
    endif()
endif()

add_compile_options(-Wall -Wextra -O3)

# Protocol Buffers
set(PROTO_FILES
    ${CMAKE_CURRENT_SOURCE_DIR}/../proto/llm_engine.proto
)

protobuf_generate_cpp(PROTO_SRCS PROTO_HDRS ${PROTO_FILES})

# gRPC generation
set(GRPC_SRCS)
set(GRPC_HDRS)
foreach(PROTO_FILE ${PROTO_FILES})
    get_filename_component(PROTO_NAME ${PROTO_FILE} NAME_WE)
    list(APPEND GRPC_SRCS "${CMAKE_CURRENT_BINARY_DIR}/${PROTO_NAME}.grpc.pb.cc")
    list(APPEND GRPC_HDRS "${CMAKE_CURRENT_BINARY_DIR}/${PROTO_NAME}.grpc.pb.h")
endforeach()

add_custom_command(
    OUTPUT ${GRPC_SRCS} ${GRPC_HDRS}
    COMMAND protobuf::protoc
    ARGS --grpc_out=${CMAKE_CURRENT_BINARY_DIR}
         --cpp_out=${CMAKE_CURRENT_BINARY_DIR}
         --plugin=protoc-gen-grpc=$<TARGET_FILE:gRPC::grpc_cpp_plugin>
         -I${CMAKE_CURRENT_SOURCE_DIR}/../proto
         ${PROTO_FILES}
    DEPENDS ${PROTO_FILES}
    COMMENT "Generating gRPC C++ sources"
)

# Source files
set(SOURCES
    src/main.cpp
    src/paged_attention.cpp
    src/batch_scheduler.cpp
    src/speculative_decoder.cpp
    src/llm_service.cpp
    src/model_loader.cpp
    ${PROTO_SRCS}
    ${GRPC_SRCS}
)

# Executable
add_executable(edgemind_llm_engine ${SOURCES})

target_include_directories(edgemind_llm_engine PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/include
    ${CMAKE_CURRENT_BINARY_DIR}
    ${LLAMA_CPP_DIR}
)

target_link_libraries(edgemind_llm_engine PRIVATE
    Threads::Threads
    protobuf::libprotobuf
    gRPC::grpc++
    gRPC::grpc++_reflection
    OpenSSL::SSL
    OpenSSL::Crypto
)

# Link llama.cpp if available
if(TARGET llama)
    target_link_libraries(edgemind_llm_engine PRIVATE llama)
endif()

# Installation
install(TARGETS edgemind_llm_engine
    RUNTIME DESTINATION bin
)
