.PHONY: build clean

build:
	CGO_ENABLED=0 go build -o sumo .

clean:
	rm -f sumo
