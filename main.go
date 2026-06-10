package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

type Result struct {
	URL    string
	Status string
	Error  error
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "http-checker",
		Short: "Check staus of URL",
		Run: func(cmd *cobra.Command, arg []string) {
			fmt.Println(`
	try go run . checkTxt --file "fileName.txt"
	Ensure that the txt file is in the current directory.

	try go run . checkURL --url "https://url.com"
	Ensure that you added https://.
				`)
		},
	}

	var file string
	checkTxtCmd := &cobra.Command{
		Use:   "checkTxt",
		Short: "Check status of a list of URLs in a txt file.",
		Run: func(cmd *cobra.Command, arg []string) {
			if file != "" {

				urls, err := readURLs(file)
				if err != nil {
					fmt.Println(err)
					return
				}

				var wg sync.WaitGroup

				ch := make(chan Result)

				for _, url := range urls {
					wg.Add(1)

					go func(url string) {
						defer wg.Done()

						status, err := checkURL(url)

						ch <- Result{
							URL:    url,
							Status: status,
							Error:  err,
						}

					}(url)
				}

				// wait until all URL-checking go routine are finished then close the channel
				go func() {
					wg.Wait()
					close(ch)
				}()

				for result := range ch {
					if result.Error != nil {
						fmt.Println(result.URL, "--> error:", result.Error)
						continue
					}

					fmt.Println(result.URL, "->", result.Status)
				}
			} else {
				fmt.Println("no file name inserted")
			}
		},
	}
	checkTxtCmd.Flags().StringVar(&file, "file", "", "file name that contains the URLs")

	var url string
	checkURLCmd := &cobra.Command{
		Use:   "checkURL",
		Short: "Check this single URL",
		Run: func(cmd *cobra.Command, args []string) {
			if url != "" {
				output, err := checkURL(url)
				if err != nil {
					fmt.Println(err)
					return
				}
				fmt.Println(output)
			} else {
				fmt.Println("no URL entered")
			}
		},
	}
	checkURLCmd.Flags().StringVar(&url, "url", "", "url to be checked")

	rootCmd.AddCommand(checkTxtCmd)
	rootCmd.AddCommand(checkURLCmd)
	rootCmd.Execute()
}

// create a list of url from a txt file, separated by new line.
func readURLs(txtFile string) ([]string, error) {
	data, err := os.ReadFile(txtFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read %v:  %w\n", txtFile, err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	urls := []string{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			urls = append(urls, line)
		}
	}
	return urls, nil
}

func checkURL(url string) (string, error) {
	client := http.Client{
		Timeout: 5 * time.Second,
	}
	resp, err := client.Get(url)
	if err != nil {
		return "", fmt.Errorf("request failed for %s: %w", url, err)
	}
	defer resp.Body.Close()

	return fmt.Sprintf("%v", resp.Status), nil
}
