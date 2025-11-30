.PHONY: create_authservice_migration
create_authservice_migration:
	migrate create -ext sql -dir migrations/authservice/ -seq $(NAME)