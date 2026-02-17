#include <iostream>
#include <memory>
#include <string>
#include <cstdlib>
#include <grpcpp/grpcpp.h>
#include "llm_service.h"

void RunServer(const std::string& server_address,
               const std::string& llm_model_path,
               const std::string& llm_checksum,
               const std::string& draft_model_path,
               const std::string& draft_checksum) {
    edgemind::LLMServiceImpl service;
    
    // Load models before starting server
    std::cout << "Loading models..." << std::endl;
    if (!service.load_models(llm_model_path, llm_checksum, draft_model_path, draft_checksum)) {
        throw std::runtime_error("Failed to load models");
    }
    
    grpc::ServerBuilder builder;
    builder.AddListeningPort(server_address, grpc::InsecureServerCredentials());
    builder.RegisterService(&service);
    
    std::unique_ptr<grpc::Server> server(builder.BuildAndStart());
    std::cout << "LLM Engine server listening on " << server_address << std::endl;
    
    server->Wait();
}

int main(int argc, char** argv) {
    std::string server_address = "unix:///tmp/edgemind-llm.sock";
    
    // Get model paths from environment variables or command line
    std::string llm_model_path = std::getenv("EDGEMIND_LLM_MODEL_PATH") 
        ? std::getenv("EDGEMIND_LLM_MODEL_PATH") 
        : "/opt/edgemind/models/llama-3-8b-q4.gguf";
    
    std::string llm_checksum = std::getenv("EDGEMIND_LLM_CHECKSUM") 
        ? std::getenv("EDGEMIND_LLM_CHECKSUM") 
        : "";
    
    std::string draft_model_path = std::getenv("EDGEMIND_DRAFT_MODEL_PATH") 
        ? std::getenv("EDGEMIND_DRAFT_MODEL_PATH") 
        : "/opt/edgemind/models/llama-160m-q8.gguf";
    
    std::string draft_checksum = std::getenv("EDGEMIND_DRAFT_CHECKSUM") 
        ? std::getenv("EDGEMIND_DRAFT_CHECKSUM") 
        : "";
    
    if (argc > 1) {
        server_address = argv[1];
    }
    if (argc > 2) {
        llm_model_path = argv[2];
    }
    if (argc > 3) {
        draft_model_path = argv[3];
    }
    
    std::cout << "EdgeMind LLM Engine" << std::endl;
    std::cout << "===================" << std::endl;
    std::cout << "Server address: " << server_address << std::endl;
    std::cout << "LLM model: " << llm_model_path << std::endl;
    std::cout << "Draft model: " << draft_model_path << std::endl;
    std::cout << std::endl;
    
    try {
        RunServer(server_address, llm_model_path, llm_checksum, draft_model_path, draft_checksum);
    } catch (const std::exception& e) {
        std::cerr << "Error: " << e.what() << std::endl;
        return 1;
    }
    
    return 0;
}
