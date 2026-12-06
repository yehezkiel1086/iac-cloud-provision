.PHONY: tofu-plan tofu-apply tofu-destroy inventory ansible-ping deploy lint test smoke

tofu-plan:
	@echo "TODO: implement tofu-plan"

tofu-apply:
	@echo "TODO: implement tofu-apply"

tofu-destroy:
	@echo "TODO: implement tofu-destroy"

inventory:
	@echo "TODO: implement inventory"

ansible-ping:
	@echo "TODO: implement ansible-ping"

deploy:
	@echo "TODO: implement deploy"

lint:
	@if command -v tofu >/dev/null 2>&1; then \
		echo "Running tofu fmt -check -recursive..."; \
		tofu fmt -check -recursive infra/opentofu; \
	else \
		echo "tofu not found, skipping"; \
	fi
	@if command -v yamllint >/dev/null 2>&1; then \
		echo "Running yamllint..."; \
		yamllint -s infra/ansible .pre-commit-config.yaml; \
	else \
		echo "yamllint not found, skipping"; \
	fi
	@if command -v ansible-lint >/dev/null 2>&1; then \
		echo "Running ansible-lint..."; \
		if [ -f infra/ansible/playbooks/site.yml ]; then \
			ansible-lint infra/ansible/playbooks/site.yml; \
		else \
			echo "No site.yml yet, skipping ansible-lint"; \
		fi; \
	else \
		echo "ansible-lint not found, skipping"; \
	fi
	@if command -v gitleaks >/dev/null 2>&1; then \
		echo "Running gitleaks..."; \
		gitleaks detect --no-banner --source .; \
	else \
		echo "gitleaks not found, skipping"; \
	fi

test:
	@echo "TODO: implement test"

smoke:
	@echo "TODO: implement smoke"
