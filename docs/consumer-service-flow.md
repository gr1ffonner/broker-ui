# Consumer Service Flow

## Architecture Overview

```mermaid
graph TB
    subgraph "ConsumerService"
        CS[ConsumerService]
        CM[consumers map<string, *ConsumerInstance>]
        KC[kafkaClient]
        RC[rabbitmqClient]
        NC[natsClient]
    end
    
    subgraph "ConsumerInstance"
        ID[ID: string]
        BT[BrokerType: string]
        CF[Config: any]
        CL[Client: ConsumerClient]
        CANCEL[CancelFunc: context.CancelFunc]
        IR[IsRunning: bool]
        CA[CreatedAt: time.Time]
    end
    
    CS --> CM
    CS --> KC
    CS --> RC
    CS --> NC
    CM --> ConsumerInstance
```

## Complete Flow Diagram

```mermaid
sequenceDiagram
    participant API as HTTP Handler
    participant CS as ConsumerService
    participant BC as Broker Client (Kafka/RabbitMQ/NATS)
    participant CI as ConsumerInstance
    participant GR as Goroutine
    
    Note over API,GR: 1. Create Consumer
    API->>CS: CreateConsumer(ctx, CreateConsumerRequest)
    CS->>CS: Generate UUID
    CS->>CS: Switch on broker type
    alt Kafka
        CS->>BC: kafkaClient.CreateConsumer(KafkaConfig)
    else RabbitMQ
        CS->>BC: rabbitmqClient.CreateConsumer(RabbitMQConfig)
    else NATS
        CS->>BC: natsClient.CreateConsumer(NATSConfig)
    end
    BC-->>CS: ConsumerClient
    CS->>CI: Create ConsumerInstance
    CS->>CS: Store in consumers map[id]
    CS-->>API: Return consumer ID
    
    Note over API,GR: 2. Start Consuming
    API->>CS: StartMsgConsuming(ctx, consumerID)
    CS->>CS: Lock mutex
    CS->>CI: Lookup consumer by ID
    CS->>CS: Check if already running
    CS->>CS: Create cancellable context
    CS->>CI: Set CancelFunc
    CS->>GR: Start goroutine
    CS->>CI: Set IsRunning = true
    CS->>CS: Unlock mutex
    CS-->>API: Return success
    
    Note over GR: Goroutine runs independently
    GR->>CI: client.StartConsuming(ctx)
    loop Until context cancelled
        CI->>CI: Read and process messages
    end
    
    Note over API,GR: 3. Stop Consuming
    API->>CS: StopConsuming(ctx, consumerID)
    CS->>CS: Lock mutex
    CS->>CI: Lookup consumer by ID
    CS->>CS: Check if running
    CS->>CI: Call CancelFunc()
    CI->>GR: Context cancelled
    GR->>CI: StartConsuming returns
    CS->>CI: client.StopConsuming()
    CS->>CI: Set IsRunning = false
    CS->>CS: Unlock mutex
    CS-->>API: Return success
    GR->>CS: Update IsRunning = false
    
    Note over API,GR: 4. Remove Consumer
    API->>CS: RemoveConsumer(ctx, consumerID)
    CS->>CS: Lock mutex
    CS->>CI: Lookup consumer by ID
    alt Consumer is running
        CS->>CI: Call CancelFunc()
        CS->>CI: client.StopConsuming()
    end
    CS->>CI: client.Close()
    CS->>CS: Delete from consumers map
    CS->>CS: Unlock mutex
    CS-->>API: Return success
```

## State Transitions

```mermaid
stateDiagram-v2
    [*] --> Created: CreateConsumer()
    Created --> Running: StartMsgConsuming()
    Running --> Stopped: StopConsuming()
    Stopped --> Running: StartMsgConsuming()
    Created --> [*]: RemoveConsumer()
    Stopped --> [*]: RemoveConsumer()
    Running --> [*]: RemoveConsumer()
```

## Method Details

### 1. CreateConsumer(ctx, CreateConsumerRequest) → (consumerID, error)

**Purpose:** Creates a new consumer instance for a specific broker

**Steps:**
1. Generate unique UUID
2. Acquire write lock
3. Switch on broker type (kafka/rabbitmq/nats)
4. Call appropriate broker client's `CreateConsumer()`
5. Create `ConsumerInstance` struct with:
   - ID
   - BrokerType
   - Config
   - Client (from broker client)
   - IsRunning = false
   - CreatedAt = now
6. Store in `consumers` map
7. Release lock
8. Return consumer ID

**Key Points:**
- Consumer is created but NOT started
- Each broker client knows how to create its specific consumer
- Thread-safe with mutex

---

### 2. StartMsgConsuming(ctx, consumerID) → error

**Purpose:** Starts consuming messages for an existing consumer

**Steps:**
1. Acquire write lock
2. Lookup consumer by ID
3. Validate not already running
4. Create cancellable context from parent context
5. Store cancel function in consumer instance
6. Launch goroutine that calls `client.StartConsuming(ctx)`
7. Set `IsRunning = true`
8. Release lock
9. Return immediately (consuming happens in background)

**Goroutine Behavior:**
- Calls `client.StartConsuming(ctx)` which blocks
- Runs until context is cancelled
- On exit, acquires lock and sets `IsRunning = false`
- Logs errors (except context.Canceled)

**Key Points:**
- Non-blocking for caller
- Each consumer has own cancellable context
- Thread-safe state updates

---

### 3. StopConsuming(ctx, consumerID) → error

**Purpose:** Gracefully stops a running consumer

**Steps:**
1. Acquire write lock
2. Lookup consumer by ID
3. Validate consumer is running
4. Call `CancelFunc()` to signal goroutine to stop
5. Call `client.StopConsuming()` for cleanup
6. Set `IsRunning = false`
7. Release lock

**Key Points:**
- Consumer remains in map (can be restarted)
- Graceful shutdown via context cancellation
- Does NOT close connection

---

### 4. RemoveConsumer(ctx, consumerID) → error

**Purpose:** Completely removes consumer (stop + close + delete)

**Steps:**
1. Acquire write lock
2. Lookup consumer by ID
3. If running:
   - Call `CancelFunc()`
   - Call `client.StopConsuming()`
4. Call `client.Close()` to cleanup resources
5. Delete from `consumers` map
6. Release lock

**Key Points:**
- Consumer cannot be used after removal
- Automatically stops if running
- Cleans up all resources

---

## Helper Methods

### GetActiveConsumers() → []string

Returns list of all consumer IDs (read lock)

### GetConsumerStatus(consumerID) → (*ConsumerInstance, error)

Returns full consumer instance info (read lock)

---

## Interfaces

### Broker Client Interfaces

```go
type KafkaClient interface {
    CreateConsumer(ctx, KafkaConfig) (ConsumerClient, error)
}

type RabbitMQClient interface {
    CreateConsumer(ctx, RabbitMQConfig) (ConsumerClient, error)
}

type NATSClient interface {
    CreateConsumer(ctx, NATSConfig) (ConsumerClient, error)
}
```

### Generic Consumer Interface

```go
type ConsumerClient interface {
    StartConsuming(ctx context.Context) error  // Blocking
    StopConsuming() error                      // Cleanup
    Close() error                               // Close connection
}
```

---

## Concurrency Model

```mermaid
graph LR
    subgraph "Main Thread"
        API[API Calls]
    end
    
    subgraph "ConsumerService"
        M[sync.RWMutex]
        MAP[consumers map]
    end
    
    subgraph "Background"
        G1[Goroutine 1]
        G2[Goroutine 2]
        GN[Goroutine N]
    end
    
    API -->|Lock/Unlock| M
    M --> MAP
    API -->|Start| G1
    API -->|Start| G2
    API -->|Start| GN
    G1 -->|Update status| M
    G2 -->|Update status| M
    GN -->|Update status| M
```

**Thread Safety:**
- `sync.RWMutex` protects `consumers` map
- Write lock: Create, Start, Stop, Remove
- Read lock: Get methods
- Each consumer goroutine runs independently
- Status updates acquire lock briefly

---

## Example Usage

```go
// Initialize service
consumerService := NewConsumerService(
    kafkaClient,
    rabbitmqClient, 
    natsClient,
)

// 1. Create consumer
req := consumerModels.CreateConsumerRequest{
    Broker: "kafka",
    KafkaConfig: consumerModels.KafkaConfig{
        Topic: "orders",
    },
}
consumerID, err := consumerService.CreateConsumer(ctx, req)

// 2. Start consuming
err = consumerService.StartMsgConsuming(ctx, consumerID)

// 3. Check status
status, err := consumerService.GetConsumerStatus(consumerID)
fmt.Println(status.IsRunning) // true

// 4. Stop consuming
err = consumerService.StopConsuming(ctx, consumerID)

// 5. Remove consumer
err = consumerService.RemoveConsumer(ctx, consumerID)
```

---

## Error Handling

| Method | Error Scenarios |
|--------|----------------|
| CreateConsumer | Broker client nil, CreateConsumer fails, unsupported broker |
| StartMsgConsuming | Consumer not found, already running |
| StopConsuming | Consumer not found, not running |
| RemoveConsumer | Consumer not found |

All methods return descriptive errors with consumer ID for debugging.

---

## Design Decisions

### Why map[string]*ConsumerInstance instead of map[string]ConsumerClient?

- Need to track metadata (broker type, config, running state, cancel func)
- Single lookup gives all info
- Can restart consumers

### Why separate Create and Start?

- Validation can happen at creation
- UI can show "created but not started" state
- Can batch create consumers, start later

### Why store CancelFunc in instance?

- Each consumer has independent lifecycle
- Can stop one consumer without affecting others
- Clean shutdown per consumer

### Why RWMutex?

- Many reads (GetActiveConsumers, GetStatus)
- Few writes (Create, Start, Stop, Remove)
- Better performance for read-heavy workload
