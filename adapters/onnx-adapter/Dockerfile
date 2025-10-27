FROM mcr.microsoft.com/onnxruntime/onnxruntime-gpu:1.15.1

# Install basic dependencies  
RUN apt-get update && apt-get install -y \
    python3-pip \
    && rm -rf /var/lib/apt/lists/*

# Install Python packages
RUN pip3 install --no-cache-dir \
    numpy \
    onnx

# App code
WORKDIR /app
COPY entrypoint.py /app/entrypoint.py

# Copy entrypoint script
# Still copy shell entrypoint (unused now) for backward-compat, but use Python by default
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

ENTRYPOINT ["python3", "/app/entrypoint.py"]