# RESP2 read operations

```mermaid
flowchart TD
    RV[ReadValue]
    RV -->|+ / -| RS[readSimple]
    RV -->|:| RI[readInteger]
    RV -->|$| RBS[readBulkString]
    RV -->|*| RA[readArray]

    RS --> RL[readLine]
    RI --> RL
    RBS --> RL
    RA --> RL

    RA -->|each element| RV
```

- `ReadValue` reads the first byte and picks a reader.
- They all use `readLine`.
- `readArray` loops back to `ReadValue` for each element.
