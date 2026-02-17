cmake_minimum_required(VERSION 3.10)
project(EdgeMindLLMChatbot)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Set source directory (parent of build directory)
set(SRC_DIR ${CMAKE_CURRENT_SOURCE_DIR}/..)

# llama.cpp paths
set(LLAMA_DIR ${SRC_DIR}/third_party/llama.cpp)
set(LLAMA_BUILD_DIR ${LLAMA_DIR}/build)

# Include directories
include_directories(${SRC_DIR}/include)
include_directories(${LLAMA_DIR}/include)
include_directories(${LLAMA_DIR}/ggml/include)

# Source files
set(SOURCES
    ${SRC_DIR}/src/simple_chatbot_llm.cpp
)

# Create executable
add_executable(edgemind_llm_chatbot ${SOURCES})

# Link llama.cpp libraries
target_link_libraries(edgemind_llm_chatbot
    ${LLAMA_BUILD_DIR}/bin/libllama.dylib
    ${LLAMA_BUILD_DIR}/bin/libggml.dylib
)

# Link system libraries
find_package(Threads REQUIRED)
target_link_libraries(edgemind_llm_chatbot Threads::Threads)

# Set rpath for finding dylibs at runtime
set_target_properties(edgemind_llm_chatbot PROPERTIES
    BUILD_RPATH "${LLAMA_BUILD_DIR}/bin"
    INSTALL_RPATH "${LLAMA_BUILD_DIR}/bin"
)

# Install target
install(TARGETS edgemind_llm_chatbot DESTINATION bin)
