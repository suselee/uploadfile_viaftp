package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/jlaffaye/ftp"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Directory   []string `yaml:"directory"`
	FTPServer   string   `yaml:"ftp_server"`
	FTPPort     int      `yaml:"ftp_port"`
	FTPUsername string   `yaml:"ftp_username"`
	FTPPassword string   `yaml:"ftp_password"`
}

var configFile = "config.yml"
var maxGoroutines = 15

func main() {
	config, err := loadConfig(configFile)
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, maxGoroutines)

	for _, dir := range config.Directory {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			if !info.IsDir() && strings.HasSuffix(info.Name(), ".xml") {
				wg.Add(1)
				sem <- struct{}{}

				go func(path string) {
					defer wg.Done()
					defer func() { <-sem }()

					err := uploadFile(config, path)
					if err != nil {
						fmt.Printf("Error uploading file: %v\n", err)
					} else {
						fmt.Printf("Uploaded: %s\n", path)
						os.Remove(path)
					}
				}(path)
			}
			return nil
		})

		if err != nil {
			fmt.Printf("Error walking the path: %v\n", err)
		}
	}

	wg.Wait()
}

func loadConfig(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func uploadFile(config *Config, path string) error {
	conn, err := ftp.Dial(fmt.Sprintf("%s:%d", config.FTPServer, config.FTPPort))
	if err != nil {
		return err
	}
	defer conn.Quit()

	err = conn.Login(config.FTPUsername, config.FTPPassword)
	if err != nil {
		return err
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	//fmt.Println(path)
	defer file.Close()

	parts := strings.Split(filepath.Base(path), "^^")
	remotePath := strings.TrimSuffix(parts[len(parts)-1], ".xml")
	ftpDir := "/" + strings.Join(parts[1:len(parts)-1], "/")
	//ss := conn.ChangeDir(ftpDir)
	if ss := conn.ChangeDir(ftpDir); ss != nil {
		log.Printf("Error changing to FTP directory %s: %v", ftpDir, ss)
		return ss
	}

	//fmt.Println(remotePath)
	return conn.Stor(remotePath, file)
}
