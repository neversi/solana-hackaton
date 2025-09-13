proto-producer:
	@echo "Generating protobuf files for taskproducer service..."
	@mkdir -p pkg/pb
	protoc --proto_path=../common/proto/googleapis \
		   --proto_path=../common/proto/grpc-gateway \
	       --proto_path=api/ \
		   --proto_path=../gmgn_parser/api/ \
	       --go_out=pkg/pb/ --go_opt=paths=source_relative \
	       --go-grpc_out=pkg/pb/ --go-grpc_opt=paths=source_relative \
	       api/taskproducer/*.proto


# Define default values
CONTAINER ?= kafka-owl
TOPIC ?= task_response_topic  # Set your default topic name here

kafka-listen-topic:
	docker exec -it $(CONTAINER) /opt/kafka/bin/kafka-console-consumer.sh \
		--bootstrap-server localhost:9092 \
		--topic $(TOPIC) \
		--from-beginning