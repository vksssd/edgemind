cmake_minimum_required(VERSION 3.20)
project(model_loader_test)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Find OpenSSL
find_package(OpenSSL REQUIRED)

# llama.cpp integration
set(LLAMA_CPP_DIR "${CMAKE_CURRENT_SOURCE_DIR}/../third_party/llama.cpp")

# Add llama.cpp as subdirectory if available
if(EXISTS "${LLAMA_CPP_DIR}/CMakeLists.txt")
    add_subdirectory(${LLAMA_CPP_DIR} llama_build EXCLUDE_FROM_ALL)
endif()

# Test executable
add_executable(test_model_loader
    ../test_model_loader.cpp
    ../src/model_loader.cpp
)

target_include_directories(test_model_loader PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/../include
    ${LLAMA_CPP_DIR}
)

target_link_libraries(test_model_loader PRIVATE
    OpenSSL::SSL
    OpenSSL::Crypto
)

# Link llama.cpp if available
if(TARGET llama)
    target_link_libraries(test_model_loader PRIVATE llama)
endif()
