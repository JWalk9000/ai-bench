package setup

import (
    "bufio"
    "errors"
    "fmt"
    "os"
    "os/exec"
    "strings"
)

// Options controls dependency installation behavior.
type Options struct {
    AssumeYes      bool   // run without interactive confirmations
    PullImagesOnly bool   // only pull adapter images, don't install system deps
    RegistryBase   string // e.g., ghcr.io/JWalk9000/ai-bench
}

// InstallDeps installs or prepares required dependencies based on detected hardware.
// Best-effort: prefers guidance and confirmation before making changes.
func InstallDeps(opts Options) error {
    if opts.RegistryBase == "" {
        opts.RegistryBase = defaultRegistryBase()
    }
    // Docker image references must be lowercase. Normalize here to avoid runtime errors.
    opts.RegistryBase = strings.ToLower(opts.RegistryBase)

    // Ensure a container runtime is available unless user requested images only.
    if !opts.PullImagesOnly {
        if !commandExists("docker") && !commandExists("podman") {
            if err := maybeInstallDocker(opts.AssumeYes); err != nil {
                return err
            }
        }
    }

    // If NVIDIA GPU present, ensure NVIDIA Container Toolkit exists for Docker.
    if commandExists("nvidia-smi") && commandExists("docker") {
        _ = ensureNvidiaContainerToolkit(opts.AssumeYes)
    }

    // Pull adapter images (best-effort).
    _ = pullAdapterImages(opts.RegistryBase)

    return nil
}

func defaultRegistryBase() string {
    if v := os.Getenv("AIBENCH_ADAPTER_REGISTRY"); v != "" {
        // Normalize to lowercase to satisfy Docker image reference requirements
        return strings.ToLower(v)
    }
    // Default to the current repo hosting on GHCR.
    return "ghcr.io/jwalk9000/ai-bench"
}

func commandExists(name string) bool {
    _, err := exec.LookPath(name)
    return err == nil
}

func runCommand(name string, args ...string) error {
    cmd := exec.Command(name, args...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    return cmd.Run()
}

func promptConfirm(question string) bool {
    fmt.Printf("%s [y/N]: ", question)
    reader := bufio.NewReader(os.Stdin)
    text, _ := reader.ReadString('\n')
    text = strings.TrimSpace(strings.ToLower(text))
    return text == "y" || text == "yes"
}

func maybeInstallDocker(assumeYes bool) error {
    fmt.Println("Container runtime not found. Docker installation is recommended.")
    fmt.Println("We'll use Docker's official convenience script (https://get.docker.com).")
    if !assumeYes && !promptConfirm("Proceed to install Docker now?") {
        return errors.New("aborted Docker installation; please install Docker or Podman manually")
    }

    // Run the official convenience script.
    // Note: Requires network and root; user may be prompted for sudo password.
    if commandExists("sudo") {
        fmt.Println("Installing Docker via get.docker.com (sudo)...")
        return runCommand("bash", "-lc", "curl -fsSL https://get.docker.com | sudo sh")
    }
    fmt.Println("Installing Docker via get.docker.com...")
    return runCommand("bash", "-lc", "curl -fsSL https://get.docker.com | sh")
}

func ensureNvidiaContainerToolkit(assumeYes bool) error {
    // Check if 'nvidia-ctk' exists (newer toolkit) or docker runtime already configured.
    if commandExists("nvidia-ctk") {
        // Try to configure docker runtime if needed.
        if err := runCommand("bash", "-lc", "sudo nvidia-ctk runtime configure --runtime=docker || true"); err == nil {
            _ = runCommand("bash", "-lc", "sudo systemctl restart docker || true")
            return nil
        }
        return nil
    }

    // Attempt package install on Debian/Ubuntu if apt-get exists.
    if commandExists("apt-get") {
        fmt.Println("Attempting to install NVIDIA Container Toolkit (Debian/Ubuntu)...")
        if !assumeYes && !promptConfirm("Install nvidia-container-toolkit via apt-get?") {
            return errors.New("skipped NVIDIA toolkit installation")
        }
        // Follow simplified steps; errors are tolerated (best-effort).
        _ = runCommand("bash", "-lc", "sudo apt-get update")
        _ = runCommand("bash", "-lc", "sudo apt-get install -y nvidia-container-toolkit")
        _ = runCommand("bash", "-lc", "sudo nvidia-ctk runtime configure --runtime=docker || true")
        _ = runCommand("bash", "-lc", "sudo systemctl restart docker || true")
        return nil
    }

    fmt.Println("NVIDIA GPU detected. For GPU containers, install NVIDIA Container Toolkit:")
    fmt.Println("Docs: https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html")
    return nil
}

func pullAdapterImages(registryBase string) error {
    if commandExists("docker") {
        images := []string{
            registryBase + "/cpu-adapter:latest",
            registryBase + "/onnx-adapter:latest",
            registryBase + "/trt-adapter:latest",
            registryBase + "/vllm-adapter:latest",
            registryBase + "/ollama-adapter:latest",
        }
        for _, img := range images {
            fmt.Printf("Pulling adapter image: %s\n", img)
            _ = runCommand("docker", "pull", img)
        }
        return nil
    }
    if commandExists("podman") {
        images := []string{
            registryBase + "/cpu-adapter:latest",
            registryBase + "/onnx-adapter:latest",
            registryBase + "/trt-adapter:latest",
            registryBase + "/vllm-adapter:latest",
            registryBase + "/ollama-adapter:latest",
        }
        for _, img := range images {
            fmt.Printf("Pulling adapter image: %s\n", img)
            _ = runCommand("podman", "pull", img)
        }
        return nil
    }
    fmt.Println("No container runtime found; skipping adapter image pulls.")
    return nil
}
