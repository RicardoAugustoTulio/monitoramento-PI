.PHONY: proto build dashboard-assets ensure-dashboard-dist

proto:
	$(MAKE) -C packages/proto proto

ensure-dashboard-dist:
	@mkdir -p "$(CURDIR)/apps/dashboard/web/dist"
	@if ! test -f "$(CURDIR)/apps/dashboard/web/dist/index.html"; then \
	  printf '%s\n' '<!DOCTYPE html><html lang="pt-BR"><meta charset="utf-8"/><title>Dashboard</title>' \
	    '<body><p>Constrói o frontend Vue com <code>make dashboard-assets</code> antes de empacotar o binário.</p></body></html>' \
	    > "$(CURDIR)/apps/dashboard/web/dist/index.html"; \
	fi

dashboard-assets:
	cd "$(CURDIR)/apps/dashboard-ui" && npm ci && npm run build
	mkdir -p "$(CURDIR)/apps/dashboard/web/dist"
	rsync -a --delete "$(CURDIR)/apps/dashboard-ui/dist/" "$(CURDIR)/apps/dashboard/web/dist/"

# Go workspace: each path is its own module; build them in turn (until a single-root refactor).
# O dashboard faz embed da pasta web/dist — `ensure-dashboard-dist` garante pelo menos placeholder.
build: ensure-dashboard-dist
	@set -e; set -x; \
	for d in apps/agent apps/ingestion apps/worker apps/analysis packages/proto packages/shared; do \
	  (cd "$(CURDIR)/$$d" && go build ./...); \
	done; \
	cd "$(CURDIR)/apps/dashboard" && go build ./...
