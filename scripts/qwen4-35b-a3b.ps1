param(
    [string]$Root = "$HOME\ai\llama.cpp",
    [string]$Cache = "$Root\models",
    [string]$Logs = "$Root\logs",
    [int]$ContextSize = 32768,
    [int]$Port = 11434,
    [string]$BindHost = "0.0.0.0"
)

# Set cache for models to avoid re-downloading
$env:LLAMA_CACHE = "$Cache"

llama serve `
    -hf unsloth/Qwen4-35B-A3B-GGUF:UD-IQ3_XXS `
    --alias qwen4 `
    -fit off `
    -ngl 99 `
    --n-cpu-moe 36 `
    --load-mode mmap `
    --lazy-mode on `
    -ot per_layer_token_embd=CPU `
    -fa on `
    -ctk q8_0 `
    -ctv q8_0 `
    -c $ContextSize `
    --jinja `
    --temp 1.0 `
    --top-p 0.95 `
    --top-k 20 `
    --min-p 0.0 `
    --host $BindHost `
    --port $Port
