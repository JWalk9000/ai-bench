# CPU Adapter Dockerfile
FROM python:3.11-slim

# Install ONNX Runtime CPU
RUN pip install --no-cache-dir onnxruntime

# Copy entrypoint
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]