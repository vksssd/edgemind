#!/usr/bin/env python3
"""Audio interface gRPC server."""

import argparse
import logging
from concurrent import futures
import grpc

# TODO: Import generated protobuf stubs
# from edgemind.proto import audio_pb2, audio_pb2_grpc

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)


class AudioInterfaceServicer:
    """Audio interface service implementation."""
    
    def StreamAudio(self, request_iterator, context):
        """Stream audio for transcription."""
        # TODO: Implement audio streaming and transcription
        logger.info("StreamAudio called")
        pass
    
    def Synthesize(self, request, context):
        """Synthesize speech from text."""
        # TODO: Implement text-to-speech synthesis
        logger.info("Synthesize called")
        pass


def serve(sock_path: str):
    """Start the audio interface gRPC server."""
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    # TODO: Register service
    # audio_pb2_grpc.add_AudioInterfaceServicer_to_server(
    #     AudioInterfaceServicer(), server
    # )
    
    server.add_insecure_port(f'unix://{sock_path}')
    server.start()
    logger.info(f"Audio interface server listening on {sock_path}")
    server.wait_for_termination()


def main():
    """Main entry point."""
    parser = argparse.ArgumentParser(description='EdgeMind Audio Interface Server')
    parser.add_argument('--config', default='config/edgemind.yaml',
                       help='Path to configuration file')
    parser.add_argument('--sock', default='/tmp/edgemind-audio.sock',
                       help='Unix socket path')
    args = parser.parse_args()
    
    logger.info(f"Starting audio interface server with config: {args.config}")
    serve(args.sock)


if __name__ == '__main__':
    main()
