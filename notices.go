// docker-compose.yml:

services:

  // PLACEHOLDER — real Nginx proxy config comes in Layer 3, to test the network mesh
  proxy:
    image: nginx:alpine
    container_name: proxy
    networks:
      - frontend-net
      - backend-net

  // PLACEHOLDER — real static site + Dockerfile comes later, it is just to test Proxy <-> front-end network
  frontend:
    image: nginx:alpine
    container_name: frontend
    networks:
      - frontend-net

  // PLACEHOLDER — real Go API + Dockerfile comes later, to test(back-end <-> DB && Proxy <-> back-end)
  backend:
    image: alpine:3.20
    container_name: backend
    command: sleep infinity   // keeps the container alive with nothing to do yet
    networks:
      - backend-net
      - db-net

  // REAL image already — Postgres will be our actual DB from Layer 1 onward.
  // Sits ONLY on db-net. Nothing except backend can reach it — not even the proxy or frontend.
  database:
    image: postgres:16-alpine
    container_name: database
    environment:
      POSTGRES_USER: appuser
      POSTGRES_PASSWORD: apppass   // placeholder — will move to a secret/.env in a later lesson
      POSTGRES_DB: appdb
    networks:
      - db-net

  database:
    image: postgres:16-alpine
    container_name: database
    environment:
      POSTGRES_USER: appuser
      POSTGRES_PASSWORD: apppass   # placeholder — will move to a secret/.env in a later lesson
      POSTGRES_DB: appdb
    volumes:
	  - ./db/init:/docker-entrypoint-initdb.d:ro		/*
      # Named volume — Docker manages this storage outside the container's
      # writable layer, so it survives `docker compose down`, container
      # recreation, and image upgrades. This satisfies "store DB on volume."
      - db-data:/var/lib/postgresql/data
      # Bind mount, read-only — Postgres auto-executes every .sql/.sh file
      # in this directory, in filename order, but ONLY on first boot with
      # an empty data directory. That's why 01-init.sql is prefixed — if
      # we add more seed files later, numbering controls run order.		*/
	networks:
      - db-net

volumes:
  db-data:
  // Declared once at top level; referenced above by name. Docker creates
  // and manages the actual storage location on the host.
      

networks:             // No shared network = no route between containers
  frontend-net:
    driver: bridge
  backend-net:
    driver: bridge
  db-net:
    driver: bridge
  monitoring-net:     // monitoring-net is declared now so the shape of the final file is visible, but nothing joins it until Layer 6.
    driver: bridge
. . .
`Test Network Boundaries:`
// --- Should SUCCEED (shared network) ---
$ docker exec proxy ping -c 2 frontend			// proxy → frontend (both on frontend-net)
$ docker exec proxy ping -c 2 backend			// proxy → backend (both on backend-net)
$ docker exec backend ping -c 2 database		// backend → database (both on db-net)
. . . .
// --- Should FAIL (no shared network — this is the actual proof) ---
$ docker exec frontend ping -c 2 database		// frontend → database : frontend has NO route to db-net
$ docker exec frontend ping -c 2 backend		// frontend → backend : frontend has NO route to backend-net
$ docker exec proxy ping -c 2 database			// proxy → database : proxy has NO route to db-net

`PLACEHOLDER in compose-file means: this will replaced later with crafted-image(image+code)`
-----
