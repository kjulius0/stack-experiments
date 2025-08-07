The goal is the creation of a production ready application stack to demonstrate
the clean use of a number of technologies.

The service stack will consist of the following services:

- A mock python LLM provider service. It has only a single procedure, which
  takes a message string and returns some hardcoded fake "LLM" response,
  streaming it token by token, and storing the received messages in a DB table.
  The python project is managed with uv.
- A central golang backend. It talks to the frontend and any other backend
  services, and implements core features like auth.
  It also provides a chat endpoint for the frontend, which receives a message,
  passes it on to the python service, and streams the response to the client,
  while it itself is getting the response streamed from python.
- A postgres database. The database schema and any migrations are managed
  through prisma, however prisma is not used as an ORM. Both backend services
  can connect to this database. This is done via DB first ORMs. there are two
  example db clients in the root directory, one for Go and one for python.
- The backend services use gRPC to communicate with each other. The schema is
  clearly and cleanly defined, and the codebase is set up in such a way that
  adding new communication between the existing services, or the addition of a
  new backend service is pleasant.
- A react frontend. It contains a login page for simple email magic link sign
  on. We assume user accounts are created manually in the DB and contain an
  email and an isCustomer flag.
  A logged in user is shown the chat interface. thats a simple text input for
  now, for submitting a message to the go backend. The streamed response is
  then rendered live while its coming in.
- The golang frontend exposes its api via an openapi v2 / swagger spec. That
  spec is generated using swaggo and the chi router integration for swaggo.
  The go backend clearly defines its DTOs.
- The whole stack is built and run using a docker compose file. Dev commands
  are defined using Taskfiles. OS level dependencies are managed using the
  flake.nix file.
- The backend code should be tested, preferrably using colocated _test files
  like golang convention.

## Auth

Auth is kept simple for now. Its a magic link email log in, but instead of
sending emails, we just check the db it the email is associated with a valid
user, and if yes, we print out a token link in the server logs.
