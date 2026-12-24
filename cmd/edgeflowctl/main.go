package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"edgeflow-gateway/internal/auth"
	"edgeflow-gateway/internal/config"
	"github.com/spf13/cobra"
)

func main() {
	var configPath string
	var adminURL string
	var token string
	root := &cobra.Command{Use: "edgeflowctl"}
	root.PersistentFlags().StringVarP(&configPath, "config", "c", "edgeflow.yaml", "configuration file")
	root.PersistentFlags().StringVar(&adminURL, "admin", "http://127.0.0.1:9090", "admin base URL")
	root.PersistentFlags().StringVar(&token, "token", "", "admin token")
	root.AddCommand(&cobra.Command{
		Use: "validate",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := config.Load(configPath)
			if err != nil {
				return err
			}
			fmt.Println("valid")
			return nil
		},
	})
	root.AddCommand(&cobra.Command{
		Use: "routes",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := config.Load(configPath)
			if err != nil {
				return err
			}
			for i, r := range c.Routes {
				fmt.Printf("%d\t%s\tpriority=%d\tpool=%s\texact=%s\tprefix=%s\n", i+1, r.ID, r.Priority, r.BackendPool, r.ExactPath, r.PathPrefix)
			}
			return nil
		},
	})
	root.AddCommand(&cobra.Command{
		Use: "status",
		RunE: func(cmd *cobra.Command, args []string) error {
			return adminGet(adminURL+"/status", token)
		},
	})
	root.AddCommand(&cobra.Command{
		Use:   "health",
		Short: "Exit with an error when the admin listener is not healthy",
		RunE: func(cmd *cobra.Command, args []string) error {
			return adminGet(adminURL+"/health", token)
		},
	})
	root.AddCommand(&cobra.Command{
		Use: "reload",
		RunE: func(cmd *cobra.Command, args []string) error {
			return adminPost(adminURL+"/reload", token)
		},
	})
	root.AddCommand(&cobra.Command{
		Use: "keygen",
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, hash, err := auth.GenerateAPIKey()
			if err != nil {
				return err
			}
			fmt.Printf("key: %s\nhash: %s\n", raw, hash)
			return nil
		},
	})
	root.AddCommand(&cobra.Command{
		Use:  "keyhash [key]",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sum := sha256.Sum256([]byte(args[0]))
			fmt.Println(hex.EncodeToString(sum[:]))
			return nil
		},
	})
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func adminGet(url, token string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	applyToken(req, token)
	return do(req)
}

func adminPost(url, token string) error {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(nil))
	if err != nil {
		return err
	}
	applyToken(req, token)
	return do(req)
}

func applyToken(req *http.Request, token string) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func do(req *http.Request) error {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("admin request failed: %s", resp.Status)
	}
	var pretty bytes.Buffer
	if json.Indent(&pretty, body, "", "  ") == nil {
		fmt.Println(pretty.String())
	} else {
		fmt.Println(string(body))
	}
	return nil
}
