package main

import (
	"fmt"
	"gemini-embedding-sample/demo"
	"os"
	"strconv"
	"strings"
)

func main() {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Fprintf(os.Stderr, "Error: GEMINI_API_KEY environment variable is not set\n")
		fmt.Fprintf(os.Stderr, "Please set it with: export GEMINI_API_KEY=\"your_api_key_here\"\n")
		os.Exit(1)
	}
	
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}
	
	command := os.Args[1]
	
	switch command {
	case "index":
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Error: insufficient arguments\n")
			fmt.Fprintf(os.Stderr, "Usage: %s index <type> <content>\n", os.Args[0])
			fmt.Fprintf(os.Stderr, "  type: text, image, video\n")
			os.Exit(1)
		}
		indexType := os.Args[2]
		content := strings.Join(os.Args[3:], " ")
		
		switch indexType {
		case "text":
			if err := demo.IndexText(apiKey, content); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
		case "image":
			if err := demo.IndexImage(apiKey, content); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
		case "video":
			if err := demo.IndexVideo(apiKey, content); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
				os.Exit(1)
			}
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown type '%s'\n", indexType)
			os.Exit(1)
		}
		
	case "search":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "Error: query is required\n")
			fmt.Fprintf(os.Stderr, "Usage: %s search <query> [options]\n", os.Args[0])
			fmt.Fprintf(os.Stderr, "Options:\n")
			fmt.Fprintf(os.Stderr, "  --type=text,image,video  Filter by media type\n")
			fmt.Fprintf(os.Stderr, "  --top=N                  Number of results (default: 5)\n")
			os.Exit(1)
		}
		
		query := ""
		mediaTypes := []string{}
		topK := 5
		
		for i := 2; i < len(os.Args); i++ {
			arg := os.Args[i]
			if strings.HasPrefix(arg, "--type=") {
				typeStr := strings.TrimPrefix(arg, "--type=")
				mediaTypes = strings.Split(typeStr, ",")
			} else if strings.HasPrefix(arg, "--top=") {
				topStr := strings.TrimPrefix(arg, "--top=")
				if k, err := strconv.Atoi(topStr); err == nil {
					topK = k
				}
			} else {
				if query == "" {
					query = arg
				} else {
					query += " " + arg
				}
			}
		}
		
		if query == "" {
			fmt.Fprintf(os.Stderr, "Error: query is required\n")
			os.Exit(1)
		}
		
		if err := demo.SearchMultimodal(apiKey, query, mediaTypes, topK); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		
	case "stats":
		if err := demo.ShowStats(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf("Usage: %s <command> [arguments]\n\n", os.Args[0])
	fmt.Println("Commands:")
	fmt.Println("  index text <content>     Index text content")
	fmt.Println("  index image <path>       Index image file")
	fmt.Println("  index video <path>       Index video file")
	fmt.Println("  search <query> [opts]    Search indexed content")
	fmt.Println("    --type=text,image,video  Filter by media type")
	fmt.Println("    --top=N                  Number of results (default: 5)")
	fmt.Println("  stats                    Show index statistics")
	fmt.Println("\nExamples:")
	fmt.Printf("  %s index text \"猫が走っている\"\n", os.Args[0])
	fmt.Printf("  %s index image ./cat.jpg\n", os.Args[0])
	fmt.Printf("  %s index video ./sample.mp4\n", os.Args[0])
	fmt.Printf("  %s search \"猫\" --type=image,video --top=10\n", os.Args[0])
}