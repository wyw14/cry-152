基于 Go 实现的 StageRig 项目，一款剧场设备安全联控服务，协调吊杆、升降台、幕机与演出场景的安全运行。

## Build

go build ./...

## Run

STAGERIG_ADDR=127.0.0.1:21252 go run ./cmd/stagerig
