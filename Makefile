BUILD_DIR=build
IOS_ARTIFACT=$(BUILD_DIR)/SshLib_iOS.xcframework
MACOS_ARTIFACT=$(BUILD_DIR)/SshLib_macOS.xcframework
COMBINED_ARTIFACT=$(BUILD_DIR)/SshLib.xcframework

LDFLAGS="-s -w"
IMPORT_PATH=sshlib

goDeps:
	go get -d ./...
	go get golang.org/x/mobile/cmd/gomobile
	gomobile init
	# go get -u github.com/golang/protobuf/protoc-gen-go

init_env: clean goDeps 
	@echo DONE

# Build iOS and macOS separately due to gomobile deployment target limitations
build_apple:
	go get golang.org/x/mobile/cmd/gomobile
	gomobile init

	mkdir -p $(BUILD_DIR)
	@echo "Building for iOS with iOS 18 deployment target..."
	IPHONEOS_DEPLOYMENT_TARGET=18.0 gomobile bind -v -ldflags $(LDFLAGS) -target=ios,iossimulator -o $(IOS_ARTIFACT) $(IMPORT_PATH)
	@echo "Building for macOS with macOS 15 deployment target..."
	MACOSX_DEPLOYMENT_TARGET=15.0 gomobile bind -v -ldflags $(LDFLAGS) -target=macos -o $(MACOS_ARTIFACT) $(IMPORT_PATH)
	@echo "Built separate XCFrameworks: $(IOS_ARTIFACT) and $(MACOS_ARTIFACT)"

clean:
	rm -rf $(BUILD_DIR)
