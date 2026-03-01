# Local Directory Sync

A lightweight rsync implementation written in Go for local directory synchronization. This tool provides essential rsync functionality for mirroring files between directories on the same machine.

## Features

- **Local Directory Sync** - Synchronize files between two directories
- **Archive Mode** - Preserve file permissions, timestamps, and symlinks
- **Dry-Run Mode** - Preview changes without making them
- **Delete Mode** - Remove files in destination that don't exist in source
- **Verbose Output** - Detailed logging of all operations
- **Smart Comparison** - Uses file size and modification time to detect changes

## Installation

### Prerequisites

- Go 1.18 or higher

### Build from Source

```bash
git clone <repository-url>
cd rsync
go build -o rsync.exe .
```

This creates the `rsync.exe` executable in the current directory.

## Usage

```bash
./rsync [flags] SOURCE DEST
```

### Flags

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--archive` | `-a` | Archive mode (equivalent to -rlptgoD). Preserves permissions, timestamps, ownership, and symlinks | false |
| `--delete` | `-d` | Delete files in the destination that do not exist in the source | false |
| `--dry-run` | `-n` | Perform a trial run without making any changes | false |
| `--verbose` | `-v` | Increase verbosity, showing each action taken | false |
| `--preserve` | `-p` | Preserve specific attributes (mode, ownership, timestamps) | [] |
| `--help` | `-h` | Show help information | false |

### Archive Mode (`-a`)

The archive flag is equivalent to combining several options:
- `-r` - Recursive
- `-l` - Preserve symlinks
- `-p` - Preserve permissions
- `-t` - Preserve modification times
- `-g` - Preserve group
- `-o` - Preserve owner
- `-D` - Preserve device files and special files

## Examples

### 1. Basic Sync

Copy all files from source to destination:

```bash
./rsync source_folder dest_folder
```

### 2. Archive Mode

Sync files while preserving metadata:

```bash
./rsync -a source_folder dest_folder
```

### 3. Preview Changes (Dry Run)

See what would happen without making any changes:

```bash
./rsync -avn source_folder dest_folder
```

Output example:
```
[dry-run] would copy: source_folder\file1.txt -> dest_folder\file1.txt
[dry-run] would copy: source_folder\file2.txt -> dest_folder\file2.txt
Sync complete. 2 action(s) taken.
```

### 4. Full Sync with Delete

Sync files and delete files in destination that don't exist in source:

```bash
./rsync -avd source_folder dest_folder
```

### 5. Complete Preview with Delete

Preview what would happen including deletions:

```bash
./rsync -avnd source_folder dest_folder
```

### 6. Preserve Specific Attributes

Only preserve certain attributes instead of full archive mode:

```bash
./rsync -v --preserve=mode --preserve=times source_folder dest_folder
```

## How It Works

### File Comparison

The tool determines if a file needs to be copied by comparing:
1. **File size** - If sizes differ, file is copied
2. **Modification time** - If source is newer than destination, file is copied

### Sync Process

1. Walk through the source directory recursively
2. For each file:
   - Create necessary directories in destination
   - Compare with existing file in destination
   - Copy if newer or if it doesn't exist
3. If `--delete` is specified:
   - Find files in destination that don't exist in source
   - Delete them

## Typical Workflow

```bash
# Create test directories
mkdir backup_source
mkdir backup_dest

# Add some files to source
echo "Important data 1" > backup_source\file1.txt
echo "Important data 2" > backup_source\file2.txt
mkdir backup_source\subfolder
echo "Nested file" > backup_source\subfolder\file3.txt

# Preview the sync (recommended first step)
.\rsync.exe -avn backup_source backup_dest

# Perform the actual sync
.\rsync.exe -av backup_source backup_dest

# Verify the result
dir backup_dest

# After making changes to source, sync again
echo "Updated content" > backup_source\file1.txt
.\rsync.exe -av backup_source backup_dest
```

## Limitations

- **Local only** - Currently supports local directory synchronization only
- **Windows symlinks** - Symlink handling may require administrator privileges on Windows
- **No delta transfer** - Files are copied in full, not incrementally

## Future Enhancements

- Remote sync via SSH
- Delta transfer (rsync algorithm)
- Progress bars
- Exclusion patterns
- Bandwidth limiting

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
