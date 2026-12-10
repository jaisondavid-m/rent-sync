# RentSync

RentSync is organized as a client/server workspace:

- [`client/`](./client/) — React and Vite browser application
- [`server/`](./server/) — Go backend module

The React client contains login, registration, email verification, password
recovery, and a session-guarded dashboard shell. The Go API provides
MySQL-backed, versioned authentication routes and SMTP delivery. See the
[server setup guide](./server/README.md) for required configuration.
