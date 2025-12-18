demo:
	bash hack/demo-kind.sh

pods:
	cd ktool && go run . pods -A

ktool-build:
	cd ktool && go build -o ktool .

ownerguard-build:
	docker build -t ownerguard:local ./ownerguard
