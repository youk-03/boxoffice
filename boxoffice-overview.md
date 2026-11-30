# Boxoffice: a simple overview

This is the "start here" page. It explains the project in plain words, then every technology: **what it is**, **why the project uses it**, and **why it's worth learning**. No prior knowledge assumed.

---

## 1. The project in one paragraph

We build the backend of a small **concert ticket website**. There's no web page to design, only the "behind the scenes" part:

- someone asks "which concerts are there?" and gets a list;
- they pick seats and **reserve** them (the seats are held for 5 minutes);
- a fake **payment** happens (sometimes it fails, on purpose);
- if payment works, the tickets are **confirmed** and an **email** is sent;
- if payment fails or nobody pays in time, the seats are **released** for someone else.

It's a small app, but it contains the problems real companies deal with every day: two people clicking the same seat at the same time, steps that happen later (payment), things that fail, and several programs that need to stay in sync.

---

## 2. The big picture

Instead of one big program, the app is split into a few **small programs** (often called *services* or *microservices*). Each one does one job:

| Program | Its job |
|---|---|
| **api** | Receives requests from users ("list concerts", "reserve seats") and saves data |
| **payment-sim** | Pretends to be a payment company (says yes 80% of the time) |
| **notifier** | Sends the confirmation emails |
| **stats** | Counts tickets sold per concert |

They talk to each other by sending **messages** ("a reservation was created", "payment succeeded") instead of calling each other directly. Everything runs on your own laptop.

> Why split it up? Real companies do this so different teams can work on different parts, and so one part can crash without taking down everything. Learning it on a small app is much easier than on a big one.

---

## 3. The technologies, one by one

Read them in this order: each builds on the previous ones.

### Docker (containers) — the foundation

**What it is:** A way to package a program with everything it needs (libraries, settings) into a single box called a **container image**. The box runs the same way on any computer.

**Analogy:** A shipping container. The ship doesn't care what's inside; it just carries standard boxes.

**Why we use it:** Each of our 4 programs, the database and the messaging system will run as containers.

**Why learn it:** It's the basic building block of modern backend and DevOps work. Almost every company uses containers. Kubernetes (next) only runs containers, so you need this first.

---

### Kubernetes — running many containers

**What it is:** A system that runs and manages lots of containers for you. You describe what you want ("run 2 copies of the api, keep the database alive"), and Kubernetes makes it happen and *keeps* it that way. If a container crashes, it restarts it automatically.

**Analogy:** An orchestra conductor, or a building manager: you say what should exist, it handles the details and fixes problems.

**Why we use it:** We have several programs plus a database and a messaging system. Kubernetes runs them all, restarts them when they crash, and lets them find each other on the network.

**Why learn it:** It's the industry standard for running applications in companies (on AWS, Google Cloud, Azure…). "Kubernetes" is one of the most requested skills in DevOps, platform and backend job postings.

**Alternatives:** Docker Compose (much simpler, but only for one machine; great for development, rarely used in production at scale).

---

### kind — Kubernetes on your laptop

**What it is:** "Kubernetes IN Docker". It creates a small, fake-but-real Kubernetes cluster on your laptop, inside Docker.

**Why we use it:** Real Kubernetes clusters cost money and live in the cloud. kind is free, starts in a minute, and you can delete and recreate it whenever you break something (which you will, and that's good).

**Why learn it:** It's the standard tool for testing Kubernetes locally, and it's widely used in CI pipelines too.

**Alternatives:** minikube, k3d. All are fine; kind is the most common in testing.

---

### Helm — installing things on Kubernetes

**What it is:** A "package manager" for Kubernetes. Installing an app on Kubernetes needs many configuration files. Helm bundles them into a **chart**, with settings you can change (number of copies, memory, etc.).

**Analogy:** An app store / `apt install` / `npm install`, but for Kubernetes.

**Why we use it:** Two ways:
1. to **install existing software** (the database system, the messaging system) with one command;
2. to **package our own programs** so they're installed the same way every time.

**Why learn it:** Most companies deploy to Kubernetes using Helm charts. Reading and writing charts is an everyday task in DevOps and platform jobs.

**Alternatives:** Kustomize (also common, simpler but less flexible).

---

### Go — the programming language

**What it is:** A programming language created by Google. Simple syntax, fast, and great for building servers and tools.

**Why we use it:** We write our 4 programs in Go. Kubernetes, Docker, Helm and most cloud tools are themselves written in Go, so it fits naturally.

**Why learn it:** Very popular for backend and cloud jobs, and easier to learn than Rust. Knowing Go also lets you read the source code of the tools you use.

**Alternatives:** Rust (powerful and loved, but much harder to learn; a good *second* language), Java, Python, Node.js.

---

### REST API — how users talk to our app

**What it is:** A common way for programs to communicate over the web using normal web addresses and **JSON** (structured text data). For example:
- `GET /v1/shows` → "give me the list of concerts"
- `POST /v1/reservations` → "reserve these seats"

**Why we use it:** It's how a website or mobile app would talk to our backend. You can test it from your terminal with a simple command (`curl`).

**Why learn it:** It's the most common type of API in the world. Almost every backend job expects you to design and build REST APIs.

**Alternatives:** gRPC (faster, used *between* internal services in bigger companies; it's a later, optional step in this project), GraphQL.

---

### PostgreSQL — the database

**What it is:** A database: the place where data is stored permanently (concerts, seats, reservations). "Postgres" for short.

**Why we use it:** We need to store reservations safely and make sure **two people can't buy the same seat**. Postgres has the tools for that (called *transactions*).

**Why learn it:** It's the most popular open-source database and appears in a huge number of job postings. SQL (the language to talk to databases) is a basic skill for any backend developer.

**Alternatives:** MySQL (similar), MongoDB (a different style of database).

---

### CloudNativePG (CNPG) — Postgres on Kubernetes

**What it is:** A tool that runs Postgres *inside* Kubernetes and manages it for you. It's what's called an **operator**: a robot that knows how to take care of one specific piece of software.

**Why we use it:** It runs **3 copies** of the database: one main copy and two backups that stay in sync. If the main copy dies, a backup takes over automatically. You can watch it happen by "killing" the main one on purpose.

**Why learn it:** "Operators" are a key Kubernetes idea used everywhere. And seeing database failover with your own eyes teaches you how real systems survive crashes.

**Honest note:** Many companies use a database managed by their cloud provider instead (like AWS RDS). But the ideas you learn here (replicas, failover, backups) are the same.

---

### NATS (JetStream) — the messaging system

**What it is:** A "post office" for programs. One program **publishes** a message ("payment succeeded"), and every program interested in that topic **receives** it. JetStream is the part of NATS that **stores** messages, so nothing is lost if a program is down for a moment.

**Analogy:** A group chat with history. You post once, everyone in the group gets it, and someone who was offline can scroll back and catch up.

**Why we use it:** When a reservation is confirmed, both the email program and the stats program need to know. Instead of the api calling each one, it posts a single message and they all react. This is called an **event-driven** system.

**Why learn it:** Event-driven systems are everywhere in modern companies (orders, payments, notifications). Understanding messages, retries and "what if a message arrives twice" is a valued skill.

**Alternatives:** **Kafka** is the most famous and appears in far more job postings, but it's heavier and more complex to run. NATS is lighter and easier to start with; the concepts transfer to Kafka later. RabbitMQ is another common option.

---

## 4. Helpers you'll meet later (no need to understand them now)

| Tool | What it does, in one line |
|---|---|
| **Envoy Gateway** | The "front door" that lets requests from outside reach our api inside Kubernetes |
| **Tilt** | Watches your code and automatically updates the app on your laptop when you save; only for local development |
| **Prometheus + Grafana** | Collect numbers about your app (requests, errors, memory) and show them as dashboards |
| **GitHub Actions** | Automatically tests and builds your code every time you push it to GitHub |
| **Argo CD** | Automatically deploys whatever is in your Git repository to Kubernetes ("GitOps"), the way most companies deploy |
| **gRPC** | Another way for programs to talk to each other, faster than REST; used internally in bigger companies |

---

## 5. A gentler learning path

The full project is big. Don't learn everything at once: add **one new technology per step**, and get each step working before moving on.

| Step | You build | You learn |
|---|---|---|
| 1 | A tiny Go program that answers `GET /v1/shows` with a fixed list | Go basics, REST API |
| 2 | Save concerts and reservations in Postgres (run with Docker) | Docker, SQL, databases |
| 3 | Run the api and Postgres on a kind cluster | Kubernetes basics |
| 4 | Package the api with Helm; install Postgres with CNPG | Helm, operators |
| 5 | Add payment-sim and NATS: reserve → pay → confirm | Event-driven systems |
| 6 | Add notifier and stats | Several services reacting to one event |
| 7 | Monitoring, automatic tests and deploys | Production tooling |

Steps 1–2 alone are already a real project. If you can explain *why* each step was needed, you'll be able to talk about it confidently in an interview.

---

## 6. Words you'll see often

| Word | Meaning |
|---|---|
| **Backend** | The part of an app that runs on servers, not in the user's browser |
| **Container / image** | A packaged program (image) and a running copy of it (container) |
| **Cluster** | A group of machines managed together by Kubernetes |
| **Pod** | Kubernetes' smallest unit: one or more containers running together |
| **Service (program)** | One of our small programs (api, notifier…) |
| **Event / message** | A short note saying "something happened" |
| **Replica** | A copy of a program or database, for safety or extra capacity |
| **Failover** | A backup automatically taking over when the main copy dies |
| **Deploy** | Putting a new version of your program into the place where it runs |
