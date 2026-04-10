import { Command, type Child } from "@tauri-apps/plugin-shell";

let sidecarChild: Child | null = null;

async function waitForHealth(): Promise<boolean> {
  for (let i = 0; i < 50; i++) {
    try {
      const res = await fetch("http://localhost:7491/health");
      if (res.ok) return true;
    } catch {
      // not ready yet
    }
    await new Promise((r) => setTimeout(r, 100));
  }
  return false;
}

export async function startSidecar(): Promise<void> {
  // Check if sidecar is already running (e.g. started manually for dev)
  try {
    const res = await fetch("http://localhost:7491/health");
    if (res.ok) {
      console.log("[sidecar] Already running, reusing existing instance");
      return;
    }
  } catch {
    // Not running yet, spawn it
  }

  try {
    const command = Command.sidecar("binaries/anishelf-go");

    command.stdout.on("data", (line) => console.log("[sidecar]", line));
    command.stderr.on("data", (line) => console.error("[sidecar]", line));
    command.on("error", (err) => console.error("[sidecar error]", err));
    command.on("close", (data) => {
      console.log("[sidecar closed]", data.code);
      sidecarChild = null;
    });

    sidecarChild = await command.spawn();
    console.log("[sidecar] Spawned, waiting for health...");
  } catch (err) {
    console.error("[sidecar] Failed to spawn:", err);
    console.log("[sidecar] Checking if server is reachable anyway...");
  }

  const healthy = await waitForHealth();
  if (!healthy) {
    throw new Error(
      "Sidecar failed to start. Try running the Go server manually:\n" +
      "  ./src-tauri/binaries/anishelf-go-aarch64-apple-darwin"
    );
  }
}

export async function stopSidecar(): Promise<void> {
  if (sidecarChild) {
    await sidecarChild.kill();
    sidecarChild = null;
  }
}
