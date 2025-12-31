# Variáveis
BUILD_TARGET = main

.PHONY: setup up down clean start test

# ==============================================================================
# COMANDOS PRINCIPAIS
# ==============================================================================

up:
	@echo "=========================================="
	@echo "1. Iniciando Redis (Docker Compose)"
	@echo "=========================================="
	cd ./.dev && docker-compose up -d


# 	@echo "=========================================="
# 	@echo "2. Criando componentes do Kafka"
# 	@echo "=========================================="
# 	./.dev/cli/bootstrap-kafka.sh

# Roda o servidor HTTP
start:
	@echo "=========================================="
	@echo "Iniciando o servidor
	@echo "=========================================="
	@go run main.go

# ==============================================================================
# COMANDOS DE GERENCIAMENTO
# ==============================================================================

# Para e remove os contêineres e a aplicação Go em background
down:
	@echo "=========================================="
	@echo "Encerrando LocalStack"
	@echo "=========================================="
	-pkill -f "./$(BUILD_TARGET)"
	cd .dev/ && docker-compose down

# Remove binários e limpa arquivos gerados
clean:
	@echo "Limpando binários..."
	rm -f $(BUILD_TARGET)

# Comando para rodar tudo
test: start producer down
