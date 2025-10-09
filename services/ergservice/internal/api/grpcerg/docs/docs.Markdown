## API gen cmd
# on root dir of pb/ and proto/ run
protoc --proto_path=proto   --go_out=pb --go_opt=paths=source_relative   --go-grpc_out=pb --go-grpc_opt=paths=source_relative   proto/erg_service.proto