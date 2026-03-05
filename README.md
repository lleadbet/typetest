# typetest

A basic, fully offline, self-contained typing speed test for the terminal, written in Go.

The UI runs inside the terminal's alternate screen buffer, similar to k9s or htop, so it does not clutter your shell history. When the test is complete it shows your net WPM, raw WPM, error rate, and a line chart of WPM over time.

## Installation

### Homebrew (Linux and MacOS)

```bash
brew tap lleadbet/typetest https://github.com/lleadbet/typetest
brew install typetest
```

### Manual download

Download the latest binary from the [releases page](https://github.com/lleadbet/typetest/releases), extract it, and place it somewhere within your `PATH`.

```bash
# Example
curl -L https://github.com/lleadbet/typetest/releases/latest/download/typetest_Linux_arm64.tar.gz \
  | tar xz
sudo mv typetest /usr/local/bin/
```

### Build from source

Requires Go 1.22 or later.

```bash
git clone https://github.com/lleadbet/typetest.git
cd typetest
go build -o typetest .
```

## Usage

Start the CLI, which will start the prompt to start the typing test. 

```bash
typetest
```


## Contributing

Bug reports and pull requests are welcome on the [GitHub repository](https://github.com/lleadbet/typetest).

## License

[MIT](LICENSE). 
