# HTTP Checker CLI

A simple Go CLI tool for checking the HTTP status of one URL or a list of URLs from a `.txt` file.

## Features

* Check a single URL
* Check multiple URLs from a text file
* Read URLs from a file line by line
* Run URL checks concurrently using goroutines
* Collect results using channels
* Wait for all checks using `sync.WaitGroup`
* Timeout HTTP requests after 5 seconds
* Built with Cobra CLI

## Tech Used

* Go
* Cobra CLI
* `net/http`
* `os.ReadFile`
* Goroutines
* Channels
* `sync.WaitGroup`
* `time.Second` timeout handling

## Installation

Clone the project and install dependencies:

```bash
go mod tidy
```

## Usage

### Show help message

```bash
go run .
```

### Check a single URL

```bash
go run . checkURL --url "https://counting.to/"
```

Example output:

```bash
200 OK
```

### Check URLs from a text file

Create a file called `urls.txt`:

```txt
https://google.com
https://counting.to/
https://github.com
```

Run:

```bash
go run . checkTxt --file "urls.txt"
```

Example output:

```bash
https://google.com -> 200 OK
https://counting.to/ -> 200 OK
https://github.com -> 200 OK
```

## Commands

### `checkURL`

Checks one URL.

```bash
go run . checkURL --url "https://example.com"
```

### `checkTxt`

Checks multiple URLs from a text file.

```bash
go run . checkTxt --file "urls.txt"
```

Each URL should be on a separate line.

## Notes

URLs should include `https://` or `http://`.

Correct:

```txt
https://example.com
```

Incorrect:

```txt
example.com
```

## Testing

Run tests with:

```bash
go test
```

The project can be tested using:

* `testing`
* `httptest`
* `testify/assert`
* `testify/require`

## What I Practiced

* Building a CLI with Cobra
* Reading files in Go
* Making HTTP requests
* Handling errors
* Using goroutines for concurrency
* Using channels to collect results
* Using `WaitGroup` to wait for goroutines
* Writing unit tests for helper functions
