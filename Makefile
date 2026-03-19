update_docs:
	docker exec zord-grit-bff-http swag init -g ./cmd/http/main.go --parseDependency --propertyStrategy pascalcase
