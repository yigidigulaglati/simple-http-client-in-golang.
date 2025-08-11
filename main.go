package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/urfave/cli/v3"
)

func main() {

	var fileHandle = ``
	var requestTimeout = 5

	var getURL = ``
	var getHeaders = []string{}
	var getQueries = []string{}

	var postFormData = []string{}
	var postHeaders = []string{}
	var postQueries = []string{}
	var postURL = ``
	var postBody = ``

	client := http.Client{
		Timeout: time.Second * time.Duration(requestTimeout),
	}

	cmd := cli.Command{
		Name:        `httper`,
		Usage:       `Make http request.`,
		UsageText:   `Make http requests, set headers, use query parameters, send body.`,
		Description: `A cli to make http requests.`,

		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:        `file`,
				OnlyOnce:    true,
				Aliases:     []string{`f`},
				Usage:       `Enter file to write to.`,
				Value:       ``,
				DefaultText: `Empty string.`,
				Destination: &fileHandle,
			},
			&cli.IntFlag{
				Name:        `timeout`,
				OnlyOnce:    true,
				Aliases:     []string{`t`},
				Usage:       `Enter timeout in seconds for request timeout`,
				Value:       5,
				DefaultText: `5 seconds`,
				Destination: &requestTimeout,
			},
		},

		Commands: []*cli.Command{
			&cli.Command{
				Name:      `get`,
				Aliases:   []string{`g`},
				Usage:     `Make a get request.`,
				UsageText: `Make a get request with header and query parameters.`,
				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name:        `query`,
						Aliases:     []string{`q`},
						Value:       []string{},
						DefaultText: `No query parameters`,
						Usage:       `Add query parameters in key=value format.`,
						Destination: &getQueries,
					},
					&cli.StringSliceFlag{
						Name:        `headers`,
						Aliases:     []string{`h`},
						Value:       []string{},
						DefaultText: `No headers.`,
						Usage:       `Set headers for the get request in key=value format.`,
						Destination: &getHeaders,
					},
					&cli.StringFlag{
						Name:        `url`,
						Required:    true,
						Aliases:     []string{`u`},
						Value:       ``,
						DefaultText: `Empty url.`,
						Usage:       `Set the url.`,
						Destination: &getURL,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {
					if c.IsSet(`timeout`) {
						client.Timeout = time.Second * time.Duration(requestTimeout)
					}

					requestURL, err := url.Parse(getURL)
					if err != nil {
						return cli.Exit(`Can not parse url. Error: `+err.Error(), 1)
					}

					qs := url.Values{}

					var keyValArr []string
					var has bool
					for _, q := range getQueries {
						has = strings.Contains(q, `=`)
						if !has {
							return cli.Exit(`Invalid query parameter. `+q, 1)
						}

						keyValArr = strings.Split(q, `=`)
						if qs.Has(keyValArr[0]) {
							qs.Add(strings.TrimSpace(keyValArr[0]), strings.TrimSpace(keyValArr[1]))
						} else {
							qs.Set(strings.TrimSpace(keyValArr[0]), strings.TrimSpace(keyValArr[1]))
						}
					}

					requestURL.RawQuery = qs.Encode()

					req, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
					if err != nil {
						return cli.Exit(`Error making new request. Err: `+err.Error(), 1)
					}

					for _, h := range getHeaders {
						has = strings.Contains(h, `=`)
						if !has {
							return cli.Exit(`Invalid header.`+h, 1)
						}
						keyValArr = strings.Split(h, `=`)
						if len(req.Header.Values(keyValArr[0])) > 0 {
							req.Header.Add(strings.TrimSpace(keyValArr[0]), strings.TrimSpace(keyValArr[1]))
						} else {
							req.Header.Set(strings.TrimSpace(keyValArr[0]), strings.TrimSpace(keyValArr[1]))
						}
					}

					req.Header.Add(`Accept`, `*/*`);

					res, err := client.Do(req)
					if err != nil {
						return cli.Exit(`Error: `+err.Error(), 1)
					}
					defer res.Body.Close()

					if c.IsSet(`file`) {
						absPath, err := filepath.Abs(fileHandle)
						if err != nil {
							_, err = io.Copy(os.Stdout, res.Body);
							if err != nil {
								fmt.Println(`Could not read response body.`)
							}
							return cli.Exit(`Could not find file. Error: `+err.Error(), 1)
						}

						file, err := os.OpenFile(absPath, os.O_RDWR|os.O_APPEND, 0600)
						if err != nil {
							_, err = io.Copy(os.Stdout, res.Body);
							if err != nil {
								fmt.Println(`Could not read response body.`)
							}
							return cli.Exit(`Could not open file. Error: `+err.Error(), 1)
						}

						fmt.Println(`Status`, res.Status)
						_, err = io.Copy(file, res.Body);
						if err != nil {
							_, err = io.Copy(os.Stdout, res.Body);
							if err != nil {
								fmt.Println(`Could not read response body.`)
							}
							return cli.Exit(`Could not write to file. Error: `+err.Error(), 1)
						}

						return nil
					}

					fmt.Println(`Status`, res.Status);
					_, err = io.Copy(os.Stdout, res.Body);
					if err != nil {
						return cli.Exit(`Could not read from response body. Error: `+err.Error(), 1)
					}

					return nil
				},
			},
			&cli.Command{
				Name:    `post`,
				Aliases: []string{`p`},
				Usage:   `Make a post request with headers, query parameters, body, `,
				Flags: []cli.Flag{
					&cli.StringSliceFlag{
						Name:        `query`,
						Aliases:     []string{`q`},
						Value:       []string{},
						DefaultText: `No query parameters`,
						Usage:       `Add query parameters in key=value format.`,
						Destination: &postQueries,
					},
					&cli.StringSliceFlag{
						Name:        `header`,
						Aliases:     []string{`h`},
						Value:       []string{},
						DefaultText: `No headers.`,
						Usage:       `Set headers for the get request in key=value format.`,
						Destination: &postHeaders,
					},
					&cli.StringFlag{
						Name:        `url`,
						OnlyOnce:    true,
						Aliases:     []string{`u`},
						Value:       ``,
						DefaultText: `Empty url.`,
						Usage:       `Set the url.`,
						Destination: &postURL,
					},
					&cli.StringSliceFlag{
						Name:        `formdata`,
						Aliases:     []string{`fd`},
						Usage:       `Set the form key values in key=value format.`,
						Value:       []string{},
						DefaultText: `Empty form.`,
						Destination: &postFormData,
					},
					&cli.StringFlag{
						Name:        `body`,
						OnlyOnce:    true,
						Aliases:     []string{`b`},
						Value:       ``,
						DefaultText: `Empty body.`,
						Usage:       `Set the body.`,
						Destination: &postBody,
					},
				},

				Action: func(ctx context.Context, c *cli.Command) error {

					requestURL, err := url.Parse(postURL)
					if err != nil {
						return cli.Exit(`Could not parse url. Error: `+err.Error(), 1)
					}

					qs := url.Values{}
					var keyValArr []string
					for _, q := range postQueries {
						if !strings.Contains(q, `=`) {
							return cli.Exit(`Invalid query parameter.`, 1)
						}

						keyValArr = strings.Split(q, `=`)

						if qs.Has(keyValArr[0]) {
							qs.Add(keyValArr[0], keyValArr[1])
						} else {
							qs.Set(keyValArr[0], keyValArr[1])
						}
					}
					requestURL.RawQuery = qs.Encode()

					var bodyReader *bytes.Reader
					var formReader *bytes.Reader
					if c.IsSet(`body`) {
						bodyReader = bytes.NewReader([]byte(postBody))
					} else {
						form := &url.Values{}

						for _, val := range postFormData {
							if !strings.Contains(val, `=`) {
								return cli.Exit(`Invalid form data.`, 1)
							}

							keyValArr = strings.Split(val, `=`)

							if form.Has(keyValArr[0]) {
								form.Add(keyValArr[0], keyValArr[1])
							} else {
								form.Set(keyValArr[0], keyValArr[1])
							}
						}

						
						formValues := form.Encode();
						if utf8.RuneCountInString(formValues ) != 0{
							formReader = bytes.NewReader([]byte(formValues));
						}
					}

					var requestBody = bytes.NewReader([]byte(``))
					if bodyReader == nil {
						requestBody = bodyReader
					} else if formReader != nil {
						requestBody = formReader
					}else{
						return cli.Exit(`No body or form data entered.`, 1);
					}

					req, err := http.NewRequest(http.MethodPost, requestURL.String(), requestBody)
					if err != nil {
						return cli.Exit(`Could not make a request. Error: `+err.Error(), 1)
					}

					for _, h := range postHeaders {
						if !strings.Contains(h, `=`) {
							return cli.Exit(`Invalid header.`, 1)
						}

						keyValArr = strings.Split(h, `=`)

						if len(req.Header.Values(keyValArr[0])) > 0 {
							req.Header.Add(keyValArr[0], keyValArr[1])
						} else {
							req.Header.Set(keyValArr[0], keyValArr[1])
						}
					}

					req.Header.Add(`Accept`, `*/*`);
				
					res, err := client.Do(req)
					if err != nil {
						return cli.Exit(`Error: `+err.Error(), 1)
					}
					defer res.Body.Close();

					if c.IsSet(`file`) {
						fmt.Println(res.Status)
						file, err := os.OpenFile(fileHandle, os.O_RDWR|os.O_APPEND, 0600)
						if err != nil {
							fmt.Println(`Could not open file.`)
							body, err := io.ReadAll(res.Body);;
							if err != nil {
								return cli.Exit(`Could not read response body. Error: `+err.Error(), 1)
							}
							fmt.Println(`Body: `, string(body))
							return cli.Exit(``, 1)
						}

						_, err = io.Copy(file, res.Body);
						if err != nil {
							fmt.Println(`Could not write to file.`)

							body, err := io.ReadAll(res.Body);
							if err != nil {
								return cli.Exit(`Could not read response body. Error: `+err.Error(), 1)
							}
							fmt.Println(`Body: `, string(body))
							return cli.Exit(``, 1)
						}
					}

					fmt.Println(res.Status)
					_, err = io.Copy(os.Stdout, res.Body);
					if err != nil {
						return cli.Exit(`Could not read response body. Error: `+err.Error(), 1)
					}
					return nil
				},
			},
		},
	}

	err := cmd.Run(context.Background(), os.Args)

	if err != nil {
		log.Fatal(err.Error())
	}
}
