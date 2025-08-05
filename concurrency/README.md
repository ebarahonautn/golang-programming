# Go Concurrency: Goroutines vs Channels vs Concurrency

## Key Concepts Comparison

| Aspect | Goroutines | Channels | Concurrency |
|--------|------------|----------|-------------|
| **What** | Lightweight threads | Communication pipes | Programming paradigm |
| **Purpose** | Execute functions concurrently | Synchronize and share data | Manage multiple tasks |
| **Creation** | `go functionName()` | `make(chan Type)` | Design pattern |
| **Memory** | ~2KB initial stack | Minimal overhead | Depends on implementation |
| **Synchronization** | sync.WaitGroup, Mutex | Built-in blocking | Various mechanisms |

## Types of Channels

### 1. Unbuffered Channels
```go
ch := make(chan int)        // Synchronous - blocks until receiver ready
```

### 2. Buffered Channels
```go
ch := make(chan int, 5)     // Asynchronous - blocks only when buffer full
```

### 3. Directional Channels
```go
func send(ch chan<- int)    // Send-only channel
func recv(ch <-chan int)    // Receive-only channel
```

## Common Patterns

### 1. Producer-Consumer
- **Goroutines**: Producer and consumer run concurrently
- **Channels**: Buffer between producer and consumer
- **Use case**: Processing pipelines, work queues

### 2. Fan-out/Fan-in
- **Fan-out**: Distribute work across multiple goroutines
- **Fan-in**: Collect results from multiple goroutines
- **Use case**: Parallel processing, load distribution

### 3. Worker Pool
- **Fixed number of worker goroutines**
- **Shared job channel**
- **Use case**: Rate limiting, resource management

### 4. Pipeline
- **Chain of processing stages**
- **Each stage is a goroutine**
- **Use case**: Data transformation, stream processing

## Best Practices

### Goroutines
- ✅ Always have a way to stop goroutines
- ✅ Use `sync.WaitGroup` for coordination
- ✅ Handle panics with `recover()`
- ❌ Don't create goroutines without bounds

### Channels
- ✅ Close channels when done sending
- ✅ Use buffered channels for async operations
- ✅ Check if channel is closed: `val, ok := <-ch`
- ❌ Don't close receive-only channels

### Concurrency
- ✅ "Don't communicate by sharing memory; share memory by communicating"
- ✅ Use channels for orchestration, mutexes for state
- ✅ Prefer composition over inheritance
- ❌ Don't use global variables for communication

## Performance Considerations

| Factor | Impact | Recommendation |
|--------|--------|----------------|
| **Goroutine count** | Too many = scheduler overhead | Use worker pools |
| **Channel buffer size** | Too small = blocking, too large = memory | Profile and tune |
| **Select statement** | Can cause starvation | Use default case or timeouts |
| **Mutex vs Channel** | Mutex faster for simple cases | Use channels for complex logic |

## When to Use What

### Use Goroutines when:
- You need concurrent execution
- Independent tasks
- Parallel processing

### Use Channels when:
- Goroutines need to communicate
- You need synchronization
- Implementing patterns (pipeline, fan-out, etc.)

### Use sync.Mutex when:
- Protecting shared state
- Simple lock/unlock scenarios
- Performance is critical

## Common Pitfalls

1. **Goroutine leaks**: Always ensure goroutines can exit
2. **Channel deadlocks**: Mismatched sends/receives
3. **Race conditions**: Concurrent access to shared variables
4. **Resource exhaustion**: Creating too many goroutines

## Example Use Cases

### Web Server
```go
// Handle each request in a goroutine
go handleRequest(conn)
```

### Data Processing Pipeline
```go
input → stage1 → stage2 → stage3 → output
```

### Worker Pool
```go
jobs := make(chan Job, 100)
for i := 0; i < numWorkers; i++ {
    go worker(jobs)
}
```

### Timeout Pattern
```go
select {
case result := <-operation():
    return result
case <-time.After(timeout):
    return errors.New("timeout")
}
```
