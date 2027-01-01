# LAN Transfer

A lightweight command-line tool written in Go for transferring files and directories between devices on the same local network.

LAN Transfer uses UDP broadcast to discover available devices and TCP to transfer files reliably, with SHA-256 verification to ensure data integrity.

## Features

- **LAN Device Discovery:** Automatically discovers other devices running LAN Transfer on the local network using UDP broadcast.
- **Manual Device Selection:** Allows entering an IP address manually when automatic discovery is not suitable.
- **Multiple File Transfers:** Sends multiple files over a single TCP connection.
- **Directory Transfers:** Supports transferring directories, including nested directories, while preserving their structure.
- **Data Integrity:** Uses SHA-256 to verify transferred files.
- **Transfer Progress:** Displays a progress bar and percentage for each file.
- **Collision Handling:** Avoids overwriting existing files and directories by generating alternative names.
- **Streaming Transfers:** Transfers file contents in chunks instead of loading entire files into memory.
- **Temporary Files:** Received files are saved to temporary files and moved to their final destination only after successful verification.

## How It Works

LAN Transfer uses two network protocols:

- **UDP** for discovering devices on the local network.
- **TCP** for transferring files and directories.

### Device Discovery

The receiving device listens for UDP discovery messages on port `8081`.

The sending device broadcasts the following message:

```text
LAN_TRANSFER_DISCOVER
```

Devices that receive this message respond with:

```text
LAN_TRANSFER_OFFER
```

The sender collects the responses, extracts the IP addresses of available devices, removes duplicates, and displays the discovered devices for selection.

A manual IP address can also be provided if the desired device is not discovered.

### File Transfer Protocol

Once a TCP connection is established on port `8080`, the sender and receiver exchange data using the following sequence:

1. **Magic Number:** The sender transmits the fixed identifier `LANTRANSFER` to identify a valid LAN Transfer connection.
2. **File Count:** The sender transmits the number of files included in the transfer as a 16-bit unsigned integer in Big Endian byte order.
3. **File Metadata:** For each file, the sender transmits a length prefix followed by its JSON-encoded metadata.
4. **File Contents:** The sender streams the file contents directly through the TCP connection.
5. **SHA-256 Hash:** After the file contents, the sender transmits the calculated SHA-256 digest.
6. **Acknowledgment:** The receiver verifies the hash, saves the file, and sends an acknowledgment.

The acknowledgment uses one byte:

| Value | Meaning |
|---|---|
| `0x01` | File received and saved successfully. |
| `0x00` | File could not be saved successfully. |

The sender waits for an acknowledgment before proceeding to the next file.

### File Metadata

Each file is described by the following structure:

```go
type FileMetadata struct {
    Name         string `json:"name"`
    FileSize     uint64 `json:"fileSize"`
    RelativePath string `json:"relativePath"`
}
```

- `Name`: Original file name.
- `FileSize`: File size in bytes.
- `RelativePath`: Relative path used to reconstruct the directory structure on the receiving device.

The relative path allows the receiver to recreate nested directories without requiring the sender to transmit the entire directory tree.

### Data Integrity

File contents are streamed while calculating their SHA-256 hash.

The receiver independently calculates the hash while writing the received data to a temporary file.

After the transfer, both hashes are compared. If they match, the temporary file is moved to its final destination and the receiver sends a successful acknowledgment.

If verification fails, the temporary file is discarded and the receiver reports a failure.

## Usage

Download the executable for your operating system from the [GitHub Releases](https://github.com/theocs2211/lan-transfer/releases) page.

No Go installation is required.

### Linux

After downloading the executable, make it executable:

```bash
chmod +x ./lan-transfer
```

**Receive files:**

```bash
./lan-transfer receive ~/Downloads
```

**Send a single file:**

```bash
./lan-transfer send ~/Documents/report.pdf
```

**Send multiple files:**

```bash
./lan-transfer send ~/Documents/report.pdf ~/Pictures/photo.png
```

**Send a directory:**

```bash
./lan-transfer send ~/Documents/project
```

### Windows

Download `lan-transfer.exe` from the Releases page and open a terminal in its directory.

**Receive files:**

```powershell
.\lan-transfer.exe receive "$env:USERPROFILE\Downloads"
```

**Send a single file:**

```powershell
.\lan-transfer.exe send "$env:USERPROFILE\Documents\report.pdf"
```

**Send multiple files:**

```powershell
.\lan-transfer.exe send "$env:USERPROFILE\Documents\report.pdf" "$env:USERPROFILE\Pictures\photo.png"
```

**Send a directory:**

```powershell
.\lan-transfer.exe send "$env:USERPROFILE\Documents\project"
```

## Network Ports

LAN Transfer uses the following ports:

| Protocol | Port | Purpose |
|---|---:|---|
| UDP | `8081` | Device discovery |
| TCP | `8080` | File transfers |

Make sure these ports are allowed by your firewall on the receiving device.

## Running from Source

LAN Transfer requires Go to run from source.

Clone the repository:

```bash
git clone https://github.com/theocs2211/lan-transfer.git
cd lan-transfer
```

**Receive files:**

```bash
go run . receive ./Downloads
```

**Send files or directories:**

```bash
go run . send ./example.txt
```

You can also pass multiple files or directories using the same syntax described in the Usage section.

## Limitations

- Both devices must be reachable over the local network.
- Automatic discovery depends on UDP broadcast support and network configuration.
- The receiving device must be running LAN Transfer before files can be sent.
- The application does not currently support resuming interrupted transfers.
- Empty directories are not preserved when transferring directories containing files.

## Technologies

- **Go**
- **TCP** for reliable file transfers.
- **UDP Broadcast** for LAN device discovery.
- **JSON** for file metadata serialization.
- **SHA-256** for data integrity verification.

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.
