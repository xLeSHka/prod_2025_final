.PHONY: docker-up
docker-up:
	docker-compose -f docker-compose.yml up --build

.PHONY: docker-down
docker-down:
	docker-compose -f docker-compose.yml down
docker-remove:
	`docker-compose -f docker-compose.yml down -v