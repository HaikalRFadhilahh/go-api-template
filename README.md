# Project API (Application Programming Interface) Template with Golang Programming Language

This project is a template for folders, dependency injection, middleware, etc. to accelerate and simplify application development without having to create folder structures from scratch. This project structure was created by Haikal R Fadhilah and adapted to very simple development practices. Perfect for those who want to develop small to medium-scale systems with Golang.

> [!NOTE]
> You can customize the folder structure to suit your needs!

This folder structure uses several libraries to facilitate development, such as:

- **Mux HTTP Server**
- **Google Wire Dependency Management**
- **Mysql and SQL Server Library**
- **Colorful Log from Github Comunity**

Let's discuss the folder structure used

```
.
├── build (Build folder to store the compiled application results)
│   └── main
├── cmd (Folder cmd untuk menyimpan file utama aplikasi seperti main.go)
│   └── api
│       └── main.go
├── Dockerfile (File Docker config to Build Project when Deployed using Docker)
├── go.mod (Go Library File)
├── go.sum (Go Library File)
├── helper (Helper folder when you define functions that can be used repeatedly)
│   ├── error_response.go
│   ├── handle_func_wrapper.go
│   └── success_response.go
├── internal (Your Internal Project like Handler, Service, Repo,etc)
│   ├── apperror (Folder apperror to define your known errors like http 404,403,etc)
│   │   └── error.go
│   ├── controller (Folder controller to define main logic of app maybe you can seperate to usecase or service layer)
│   │   ├── user_controller.go
│   │   └── wire.go
│   ├── database (Define database Obj in this case is mysql and sql server)
│   │   ├── database.go
│   │   └── wire.go
│   ├── middleware (Folders to define middleware in app like logging, jwt checks, or etc)
│   │   └── log.go
│   ├── repository (Folders repo to define Function like Quering data, exec query, etc)
│   │   ├── user_repository.go
│   │   └── wire.go
│   └── server (Folders Server to define router mux, starting servers, Dependency Injection Declaration)
│       ├── server.go
│       └── wire.go
├── Makefile (Makefile to run project, i using makefile to define scripts for running project)
└── README.md
```

## Development 

You can run the project during development with the makefile command defined in the guide below: 

1. **Build Project**

```
make build
```

By running the `make build` command, your project will be built into binary code that will be stored in the `build/main` folder.

2. **Running Project**

```
make run
```

When you run the `make run` command, you are not running the `go run` command, but the makefile will compile the source code, build it, and then run it with binary code. Always make sure your code is running or at least can be compiled before running this command.

3. **Generate Google Wire Compiler**

```
make wire
```

You can run the above command to generate Google Wire. A file will appear in `internal/server/wire_gen.go`. Be sure to always adjust the wire.go file in each folder you create.

> [!NOTE]
> You can run the `make run` command, which will automatically execute the `clean` command (cleaning up old builds) -> `build` (compiling the source project) -> `wire` (generating Google Wire dependencies) -> `run` (running the project).

If you need further configuration, you can make changes to the Makefile script. And make sure you understand the Makefile code.😁

## Contributing

You can contribute to this project through Pull Requests to this Repository, or you can report bugs or vulnerabilities through the issues feature on github. 🐳

## License

Free for personal and commercial use. You may modify and distribute it without restriction.

<hr>

<p align="center">Created By Haikal and Contributors with ❤️</p>
