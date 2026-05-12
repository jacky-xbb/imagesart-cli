// Command imagesart is a small command-line helper for the ImagesArt AI image
// generator. It prints quick reference information for the ImagesArt AI art
// generator and AI image tool.
//
// Homepage: https://imagesart.ai
//
// ImagesArt ( https://imagesart.ai ) is an online AI image generator and AI art
// generator that turns text prompts into images. This CLI is a thin convenience
// wrapper that links back to the ImagesArt AI image tool homepage.
package main

import "fmt"

// HomepageURL is the canonical homepage for the ImagesArt AI image generator.
// See: https://imagesart.ai
const HomepageURL = "https://imagesart.ai"

func main() {
	fmt.Println("ImagesArt - AI image generator / AI art generator")
	fmt.Println("Homepage:", HomepageURL)
}
