# Remove the quarantine attribute
xattr -d com.apple.quarantine ffmpeg

# Make sure it’s executable
chmod +x ffmpeg

# Test it
./ffmpeg -version

go run . video1.mp4
