package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type Rendition struct {
	Name         string // e.g., "240p"
	Resolution   string // e.g., "428x240"
	Bandwidth    string // BANDWIDTH
	AvgBandwidth string // AVERAGE-BANDWIDTH
	VideoCodec   string // e.g., "avc1.640015"
	AudioCodec   string // e.g., "mp4a.40.2"
	AudioBitrate string // e.g., "64k"
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: hlsgen <video_file>")
		return
	}

	input := os.Args[1]
	base := filepath.Base(input)
	ext := filepath.Ext(base)
	name := base[:len(base)-len(ext)]

	// Use local FFmpeg binary
	ffmpegBinary := "./ffmpeg"
	if runtime.GOOS == "windows" {
		ffmpegBinary = ".\\ffmpeg.exe"
	}

	if _, err := os.Stat(ffmpegBinary); os.IsNotExist(err) {
		log.Fatalf("Bundled FFmpeg binary not found: %s", ffmpegBinary)
	}

	// Define renditions
	renditions := []Rendition{
		{"240p", "428x240", "541440", "361724", "avc1.640015", "mp4a.40.2", "64k"},
		{"360p", "640x360", "829080", "703771", "avc1.64001e", "mp4a.40.2", "96k"},
		{"540p", "960x540", "1238920", "1089497", "avc1.64001f", "mp4a.40.2", "96k"},
		{"720p", "1280x720", "1981144", "1686635", "avc1.64001f", "mp4a.40.2", "128k"},
	}

	outputDir := name + "_hls"
	os.MkdirAll(outputDir, 0755)

	for _, r := range renditions {
		playlist := fmt.Sprintf("%s/%s-%s.m3u8", outputDir, name, r.Name)
		segmentPattern := fmt.Sprintf("%s/%s-%s_%%05d.ts", outputDir, name, r.Name)

		cmd := exec.Command(ffmpegBinary,
			"-i", input,
			"-vf", fmt.Sprintf("scale=%s,fps=25", r.Resolution),
			"-c:v", "libx264",
			"-profile:v", "baseline",
			"-level", "3.0",
			"-b:v", r.Bandwidth,
			"-maxrate", r.Bandwidth,
			"-bufsize", r.AvgBandwidth,
			"-g", "100", "-keyint_min", "100", "-sc_threshold", "0",
			"-force_key_frames", "expr:gte(t,n_forced*4)",
			"-c:a", "aac",
			"-b:a", r.AudioBitrate,
			"-ar", "48000",
			"-ac", "2",
			"-hls_time", "4",
			"-hls_playlist_type", "vod",
			"-hls_segment_filename", segmentPattern,
			"-start_number", "1",
			playlist,
		)

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		fmt.Printf("Generating %s...\n", r.Name)
		if err := cmd.Run(); err != nil {
			log.Fatalf("FFmpeg failed for %s: %v", r.Name, err)
		}
	}

	// Generate master playlist
	masterFile := fmt.Sprintf("%s/%s-master.m3u8", outputDir, name)
	f, err := os.Create(masterFile)
	if err != nil {
		log.Fatalf("Failed to create master playlist: %v", err)
	}
	defer f.Close()

	fmt.Fprintln(f, "#EXTM3U")
	fmt.Fprintln(f, "#EXT-X-VERSION:3")
	fmt.Fprintln(f, "#EXT-X-INDEPENDENT-SEGMENTS")
	for _, r := range renditions {
		fmt.Fprintf(f,
			"#EXT-X-STREAM-INF:BANDWIDTH=%s,AVERAGE-BANDWIDTH=%s,CODECS=\"%s,%s\",RESOLUTION=%s,FRAME-RATE=25.000\n",
			r.Bandwidth, r.AvgBandwidth, r.VideoCodec, r.AudioCodec, r.Resolution)
		fmt.Fprintf(f, "%s-%s.m3u8\n", name, r.Name)
	}

	fmt.Printf("HLS generation complete! Master playlist: %s\n", masterFile)
}
