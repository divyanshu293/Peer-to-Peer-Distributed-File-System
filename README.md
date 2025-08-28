# Distributed File Storage System

A peer-to-peer (P2P) distributed file storage system implemented in Go. This project allows multiple nodes to securely store, retrieve, and share files across a network, with each node acting as both a client and a server.

---

## Features

- **Distributed Storage:** Files are stored and accessible across multiple nodes.
- **Peer-to-Peer Networking:** Nodes communicate directly without a central server.
- **Content-Addressable Storage:** Efficient file organization and lookup using hashes.
- **Encryption:** Secure file transfer using AES encryption.
- **Extensible Design:** Modular codebase for easy feature addition.

---

## Project Structure

```
file_distributed_system/
├── main.go          # Entry point, sets up and runs file servers
├── server.go        # FileServer logic: networking, peer management, file ops
├── store.go         # Local file storage and content-addressable paths
├── crypto.go        # Encryption, decryption, key generation utilities
├── p2p/             # Peer-to-peer networking layer
│   ├── encoding.go
│   ├── handshake.go
│   ├── message.go
│   ├── tcp_transport.go
│   ├── tcp_transport_test.go
│   └── transport.go
```

---

## Getting Started

### Prerequisites

- Go 1.18 or newer
- Linux (recommended, but should work on other OSes)

### Installation

1. Clone the repository:
    ```sh
    git clone https://github.com/yourusername/file_distributed_system.git
    cd file_distributed_system
    ```

2. Install dependencies:
    ```sh
    go mod tidy
    ```

### Running the Project

Start the distributed file servers and test file operations:

```sh
go run main.go
```

This will:
- Start three file server nodes on different ports.
- Store, delete, and retrieve files in a distributed manner.

---

## How It Works

- **Node Startup:** Each node starts with its own address and can connect to others for peer discovery.
- **File Storage:** Files are saved locally and broadcast to peers, encrypted for security.
- **File Retrieval:** Files are fetched from local storage or requested from peers if not found.
- **Peer Management:** Nodes maintain a list of connected peers for communication.

---

## Customization

- **Add More Nodes:** Modify `main.go` to start more servers or change bootstrap addresses.
- **Change Storage Root:** Adjust the `StorageRoot` option in `makeServer`.
- **Encryption:** Uses AES; see `crypto.go` for details.

---

## Contributing

Pull requests and issues are welcome! Please open an issue to discuss major changes.

---

## License

MIT License

---

## Acknowledgements

- [foreverstore/p2p](https://github.com/divyanshu293/Peer-to-Peer-Distributed-File-System) for the P2P networking library.

---

## Contact

For questions or suggestions, open an issue or contact [ydivyanshu1999@gmail.com](mailto:ydivyanshu1999@gmail.com)