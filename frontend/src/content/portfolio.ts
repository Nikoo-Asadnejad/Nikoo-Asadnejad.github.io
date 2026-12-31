export type Project = {
  resumeOrder?: number;
  slug: string;
  title: string;
  description: string;
  summary?: string;
  technologies: string[];
  featuredTechnologies?: string[];
  repositoryUrl: string;
  featured: boolean;
};

export type Experience = {
  company: string;
  companyLogo: string;
  companyUrl?: string;
  companySummary?: string;
  role: string;
  period: string;
  duration: string;
  achievements: string[];
};

export const profile = {
  name: "Nikoo Asadnejad",
  nameFa: "نیکو اسدنژاد",
  title: "Senior Software Engineer",
  email: "nikoo.asadnejad.work@gmail.com",
  phone: "+989101330730",
  location: "Tehran, Iran",
  github: "https://github.com/Nikoo-Asadnejad",
  linkedin: "https://www.linkedin.com/in/nikoo-asadnejad-84611b180/",
  medium: "https://medium.com/@nikoo.asadnejad.work",
  portrait: "/assets/nikoo-asadnejad-profile.webp",
  cv: "/assets/nikoo-asadnejad-cv.pdf",
  cvPreview: "/assets/nikoo-asadnejad-cv-preview.html",
  shortSummary:
    "I am a Senior Software Engineer, backend developer, and software consultant designing reliable, high-performance software with C#, .NET, distributed systems, and modern architecture practices. I am also familiar with Agentic AI, RAG, LangChain, and LangGraph.",
  summary: [
    "Senior Software Engineer with 5+ years of experience building scalable, business-critical applications using **C#/.NET**. Strong background in **system design**, **software architecture**, **distributed systems**, microservices, event-driven architecture, Domain-Driven Design (DDD), and Command Query Responsibility Segregation (CQRS), with a focus on performance, reliability, and maintainability. Experienced in production observability using **OpenTelemetry**, ELK, and Grafana.",
    "Combining software engineering with practical AI solutions, I develop **AI agent skills** and custom tools for production incident investigation and financial discrepancy analysis, and automate development workflows using **autonomous coding agents**.",
    "Beyond the Microsoft ecosystem, I have knowledge of **Python**, foundational knowledge of Go, and familiarity with Linux, Docker, **Kubernetes**, and cloud-native technologies. My personal projects include **LLM-powered applications** and AI agents built with **LangChain** and **LangGraph**, as well as Model Context Protocol (MCP) tools. My security-focused **Retrieval-Augmented Generation (RAG)** system uses Qdrant, hybrid retrieval with dense vector search and sparse BM25 retrieval, **cross-encoder reranking**, and retrieval and generation evaluation. I use Claude Code, Cursor, and Codex to streamline software delivery.",
    "Currently pursuing a **Master’s degree in Software Engineering** with a strong interest in **AI research**. Passionate about solving complex engineering challenges, exploring emerging technologies, and delivering meaningful business value.",
  ],
};

export const technologyHighlights = [
  { name: "C#", icon: "csharp" },
  { name: ".NET", icon: "dotnet" },
  { name: "SQL Server", icon: "sqlserver" },
  { name: "Entity Framework", icon: "entityframework" },
  { name: "RabbitMQ", icon: "rabbitmq" },
  { name: "Redis", icon: "redis" },
  { name: "MongoDB", icon: "mongodb" },
  { name: "Elasticsearch", icon: "elasticsearch" },
  { name: "Docker", icon: "docker" },
  { name: "Kubernetes", icon: "kubernetes" },
  { name: "Python", icon: "python" },
  { name: "Go", icon: "go" },
  { name: "Git", icon: "git" },
  { name: "JavaScript", icon: "javascript" },
  { name: "Linux", icon: "linux" },
  { name: "LangChain", icon: "langchain" },
  { name: "LangGraph", icon: "langgraph" },
] as const;

export const projects: Project[] = [
  {
    slug: "security-knowledge-assistant",
    resumeOrder: 1,
    title: "AI Security Knowledge Assistant",
    summary: "Built and evaluated a Python RAG assistant for OWASP guidance. Combined dense embeddings and BM25 with reciprocal rank fusion and cross-encoder reranking. Checked retrieval quality, answer correctness, and abstention.",
    description:
      "Built a security-focused RAG assistant over OWASP LLM security documentation using Python, FastAPI, LangChain, Qdrant, PostgreSQL, and Ollama/Qwen. Implemented parent–child chunking, bi-encoder dense embeddings, sparse BM25 retrieval, Reciprocal Rank Fusion (RRF), and cross-encoder reranking. Generated answers with source citations and evaluated retrieval and generation using labeled questions, Recall@3, Precision@3, MRR@3, nDCG@3, and answer correctness and abstention checks.",
    technologies: [
      "Python", "FastAPI", "LangChain", "Ollama", "Qwen", "RAG", "Qdrant", "PostgreSQL", "BM25", "RRF", "Evaluation",
      "Bi-encoder", "Cross-encoder", "Reranking", "RAG Pipeline", "Dense Vectors", "Sparse Vectors",
    ],
    featuredTechnologies: ["Python", "RAG Pipeline", "Reranking", "BM25", "Cross-encoder"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Security-Knowledge-Assistant",
    featured: true,
  },
  {
    slug: "devagent",
    resumeOrder: 2,
    title: "DevAgent",
    summary: "Built a LangGraph workflow that turns GitHub issues into draft pull requests. Runs Codex through OpenHands and ACP in a per-task Docker sandbox, then builds, tests, and scans changes before opening a draft for review.",
    description:
      "Turns GitHub issues into draft pull requests using Python, FastAPI, LangGraph, Pydantic, OpenHands, Docker, and Gitleaks. Clones the repository into an isolated sandbox for each task, where OpenHands runs Codex through the Agent Client Protocol (ACP). Builds, tests, and scans changes before opening a draft pull request for review.",
    technologies: ["Python", "FastAPI", "LangGraph", "OpenHands", "ACP", "Docker", "Codex", "Pydantic", "Gitleaks"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/DevAgent",
    featured: true,
  },
  {
    slug: "notification-service",
    resumeOrder: 5,
    title: "NotificationService",
    summary: "Designed a .NET notification platform around asynchronous RabbitMQ messaging. A central API dispatches requests to independent email, SMS, and push services so each delivery channel can scale separately.",
    description:
      "Built a microservice-based notification platform using asynchronous RabbitMQ messaging. A central API processes notification requests and dispatches them to dedicated email, SMS, and push notification microservices, enabling scalable, reliable, and decoupled delivery.",
    technologies: ["C#", ".NET", "RabbitMQ", "Microservices"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/NotificationService",
    featured: true,
  },
  {
    slug: "manufacturing-system",
    resumeOrder: 3,
    title: "ManufacturingSystem",
    summary: "Built a .NET 10 worker that turns sensor readings into immutable snapshots. Used TPL Dataflow and bounded Channels for asynchronous processing, with SemaphoreSlim and consistent lock ordering to prevent deadlocks.",
    description:
      "Built a .NET 10 worker for sensor-driven manufacturing workflows. Combines temperature and pressure measurements into immutable snapshots, evaluates rules, and coordinates shared machine resources. Uses TPL Dataflow (BroadcastBlock<T> and bounded BufferBlock<T>) and bounded .NET Channels for asynchronous processing, SemaphoreSlim for resource synchronization, Interlocked and Volatile for atomic state changes and memory visibility, and consistent resource ordering to prevent deadlocks.",
    technologies: ["C#", ".NET 10", "Concurrency", "TPL Dataflow", "Channels", "SemaphoreSlim"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/ManufacturingSystem",
    featured: true,
  },
  {
    slug: "observability",
    title: "Observability",
    summary: "Built an extensible C# library that brings health checks, metrics, distributed tracing, and logging to .NET applications with minimal setup.",
    description:
      "A lightweight, extensible C# library that adds health checks, metrics, tracing, and logging to .NET applications with minimal setup.",
    technologies: ["C#", ".NET", "OpenTelemetry", "Observability"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Observability",
    featured: true,
  },
  {
    slug: "linkedin-post-creator-agent",
    resumeOrder: 7,
    title: "LinkedIn Post Creator Agent",
    summary: "Built a multi-agent workflow with Python, LangChain LCEL, and Ollama. Retrieves sources when needed and runs writing and image generation concurrently to produce grounded LinkedIn drafts.",
    description:
      "Built a multi-agent AI system using Python, LangChain (LCEL), and Ollama to generate ready-to-publish LinkedIn posts and images. Uses asynchronous parallel execution: a search agent researches topics when needed, while content and image generation agents run concurrently, grounding content in retrieved information.",
    technologies: ["Python", "LangChain", "LCEL", "Ollama", "Agentic AI"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/post_creator_agent",
    featured: true,
  },
  {
    slug: "practical-bash-scripts",
    title: "Practical Bash Scripts",
    summary: "Built Bash scripts for Linux operations, covering backups, service checks, system monitoring, and operational alerts.",
    description:
      "A collection of practical Linux scripts for system maintenance, monitoring, automation, service checks, backups, and operational alerts.",
    technologies: ["Bash", "Linux", "Automation"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Practical_BashScripts",
    featured: true,
  },
  {
    slug: "kibana-dashboard-generator",
    resumeOrder: 6,
    title: "Kibana Dashboard Generator",
    summary: "Built a Python tool that reads OpenAPI specs and generates Kibana panels for each endpoint. It visualizes HTTP status distributions to help identify anomalies and investigate reliability issues.",
    description:
      "Automates the generation of Kibana dashboards from Swagger/OpenAPI specifications. Analyzes each controller and creates endpoint-level monitoring panels for operational metrics, including HTTP status code distributions, to support performance monitoring, anomaly detection, and reliability investigations.",
    technologies: ["Python", "Kibana", "OpenAPI", "Observability"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/kibana_dashboard_generator",
    featured: true,
  },
  {
    slug: "shopping-mcp",
    resumeOrder: 4,
    title: "Shopping MCP",
    summary: "Built read-only MCP tools in Python for product discovery. Supports budget-aware search, offer comparison, and buyer review summaries, and makes missing or uncertain store information explicit.",
    description:
      "Developed read-only Model Context Protocol (MCP) tools for Iranian online stores, initially focused on Digikala. Helps users find products by needs and budget, understand buyer reviews, and compare available offers while making missing or uncertain information explicit. Additional store integrations are planned.",
    technologies: ["Python", "MCP", "FastMCP", "FastAPI", "Pydantic", "HTTPX"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Shopping-MCP",
    featured: true,
  },
  {
    slug: "code-reviewer",
    title: "CodeReviewer",
    description:
      "An AI-powered pull-request review system designed to automate code reviews across repositories, issue trackers, and multiple large language models.",
    technologies: ["C#", ".NET", "AI", "Code Review"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/CodeReviewer",
    featured: false,
  },
  {
    slug: "graceful-shutdown",
    title: "GracefulShutdown",
    description:
      "A lightweight .NET library for safely shutting down applications while allowing critical operations to complete, with support for draining and Kubernetes-aware application lifecycles.",
    technologies: ["C#", ".NET", "Kubernetes", "Graceful Shutdown"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/GracefulShutdown",
    featured: false,
  },
  {
    slug: "product-service",
    title: "ProductService",
    description:
      "A sample product service that demonstrates Domain-Driven Design, CQRS, domain events, FluentValidation, and Clean Architecture for scalable and maintainable .NET applications.",
    technologies: ["C#", ".NET", "DDD", "CQRS"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/ProductService",
    featured: false,
  },
  {
    slug: "linux-commands-cheat-sheet",
    title: "Linux Commands Cheat Sheet",
    description:
      "A practical reference for common Linux commands covering system navigation, files and permissions, process and service management, networking, SSH, package management, scheduling, and system monitoring.",
    technologies: ["Linux", "Shell", "System Administration", "LPIC"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Linux-Commands-Cheat-Sheet",
    featured: false,
  },
  {
    slug: "design-patterns",
    title: "DesignPatterns",
    description:
      "A practical C# guide to commonly used creational, structural, and behavioral design patterns, with explanations and examples that demonstrate their real-world application.",
    technologies: ["C#", ".NET", "Design Patterns", "OOP"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/DesignPatterns",
    featured: false,
  },
  {
    slug: "in-memory-event-broadcaster",
    title: "InMemoryEventBroadcaster",
    description:
      "A bounded, in-process .NET 10 event distribution library that uses channels and TPL Dataflow to provide non-blocking publishing and isolated subscriber buffers.",
    technologies: ["C#", ".NET 10", "Channels", "TPL Dataflow"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/InMemoryEventBroadcaster",
    featured: false,
  },
  {
    slug: "python-scripts",
    title: "Python Scripts",
    description:
      "A collection of focused, self-contained Python scripts for improving daily productivity and automating routine tasks.",
    technologies: ["Python", "Scripting", "Automation"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/python_scripts",
    featured: false,
  },
  {
    slug: "linux-nfs-file-sharing",
    title: "Linux NFS File Sharing",
    description:
      "A practical guide to configuring NFS server and client file sharing on Linux, including exports, permissions, firewall rules, service management, mounting, and verification.",
    technologies: ["Linux", "NFS", "Shell", "System Administration"],
    repositoryUrl: "https://github.com/Nikoo-Asadnejad/Linux-NFS-FileSharing",
    featured: false,
  },
];

export const experiences: Experience[] = [
  {
    company: "Fly Today",
    companyLogo: "/assets/companies/flytoday.jpeg",
    companyUrl: "https://www.flytoday.ir/",
    companySummary:
      "One of Iran’s leading travel technology companies, with a team of up to 400 employees, connecting travelers to 900+ airlines and 2.5M hotels worldwide through a unified booking platform. Its platform recorded 300M+ website visits and 110% growth in new-user registrations in 2024–25.",
    role: "Senior Backend Engineer",
    period: "Oct 2022 – Present",
    duration: "4 years 2 months",
    achievements: [
      "Owned the end-to-end delivery of train, bus, and activities booking systems and hotel recommendation systems, from requirements analysis and architecture design through development, deployment, monitoring, and maintenance.",
      "Designed and developed scalable systems using **Clean Architecture**, **DDD**, **CQRS**, **microservices**, **Service-Oriented Architecture (SOA)**, and **modular monoliths**, with **gRPC**, **RabbitMQ**, **SignalR**, **YARP**, and **Ocelot**.",
      "Designed a financial ledger system using **Event Sourcing**, focusing on transaction traceability, consistency, and auditability.",
      "Improved API throughput and performance through **Redis** and in-memory caching, asynchronous and parallel programming, SQL query optimization, and **MongoDB** indexing.",
      "Implemented an external wallet system using the **Chain of Responsibility**, **Strategy**, and **Factory** design patterns, focusing on extensibility and maintainability.",
      "Implemented fuzzy and semantic hotel search using **Elasticsearch** to improve search relevance.",
      "Enhanced observability and reliability using **OpenTelemetry**, **ELK**, **Prometheus**, distributed tracing, metrics, health checks, retry policies, and circuit breakers.",
      "Designed **CI/CD pipelines**, containerized applications with **Docker**, and developed unit and architectural tests to ensure code quality and architectural consistency.",
      "Developed **AI agent skills** and custom tools for production incident investigation and financial discrepancy analysis. Automated troubleshooting using **Elasticsearch**, **OpenTelemetry**, and **Seq** logs, application pool health checks, and dependency monitoring; correlated financial transaction and supplier logs in Elasticsearch to identify discrepancies and potential root causes.",
      "Automated development workflows using **AI coding agents** with specialized skills to retrieve tasks, plan implementations, post comments and notify assignees when clarification is needed, implement changes, create pull requests, and address review feedback from **Grok**. Built an **observer agent** to monitor agent health and report task progress, completed work, and execution status.",
      "Conducted **code reviews** and **mentored junior developers**.",
    ],
  },
  {
    company: "Kahkeshan Group of Companies | Karan",
    companyLogo: "/assets/companies/kahkeshan.jpeg",
    companyUrl: "http://www.kahkeshandana.com/",
    companySummary:
      "An enterprise technology and cybersecurity company within Kahkeshan Group, building software, hardware, and information security solutions for businesses and organizations.",
    role: "Backend Engineer",
    period: "Aug 2021 – Oct 2022",
    duration: "1 year 2 months",
    achievements: [
      "Developed new features and refactored legacy APIs in the Karan project (12 microservices) using **ASP.NET Core**, **SQL Server**, **Redis**, and **MongoDB**.",
      "Deployed and maintained a web crawler application and Telegram bots on **Linux** servers.",
      "Optimized search queries, achieving **3× faster performance**.",
      "Designed and implemented a multi-gateway payment service using the **Factory** pattern for flexible payment integrations.",
      "Built a JobAlert matching service using **RabbitMQ** and **Quartz** jobs to automatically match resumes with relevant job ads based on skills and requirements.",
    ],
  },
  {
    company: "Kahkeshan Group of Companies | Karan",
    companyLogo: "/assets/companies/kahkeshan.jpeg",
    companyUrl: "http://www.kahkeshandana.com/",
    role: "Software Support and QA Specialist",
    period: "Sep 2018 – Oct 2022",
    duration: "4 years 1 month",
    achievements: [],
  },
];


export const education = [
  {
    degree: "Master of Software Engineering",
    institution: "Azad University, Science and Research Branch",
    period: "2024 - Present",
  },
  {
    degree: "Bachelor of Software Engineering",
    institution: "Azad University, Tehran North Branch",
    period: "2018 - 2022",
  },
];

export type Certification = {
  title: string;
  provider: string;
  issued: string;
  duration?: string;
  topics: string;
  preview?: string;
  document?: string;
};

export const certifications: Certification[] = [
  { title: "AI for Developers Conference", provider: "Dubai World Trade Centre", issued: "Oct 2025", topics: "Certificate of attendance as a delegate at GITEX Global.", preview: "/assets/certificates/ai-for-developers-conference.jpeg", document: "/assets/certificates/ai-for-developers-conference.jpeg" },
  { title: "Docker and Kubernetes", provider: "CanDo", issued: "Mar 2025", duration: "60h", topics: "Docker, Docker Swarm, Kubernetes", preview: "/assets/certificates/docker-kubernetes-preview.jpg", document: "/assets/certificates/docker-kubernetes.pdf" },
  { title: "LPIC-2", provider: "Arjang", issued: "Jul 2024", duration: "50h", topics: "Linux kernel, systemd, NGINX", preview: "/assets/certificates/lpic-2.jpeg", document: "/assets/certificates/lpic-2.jpeg" },
  { title: "LPIC-1", provider: "CanDo", issued: "Apr 2024", duration: "45h", topics: "Linux commands, Bash scripts", preview: "/assets/certificates/lpic-1-preview.jpg", document: "/assets/certificates/lpic-1.pdf" },
  { title: "ASP.NET Core", provider: "Kahkeshan Noor", issued: "Nov 2021", duration: "15h", topics: ".NET Core, REST APIs", preview: "/assets/certificates/asp-net-core-preview.jpg", document: "/assets/certificates/asp-net-core.pdf" },
  { title: "MCSA Web Applications", provider: "Kahkeshan Noor", issued: "Aug 2020", duration: "140h", topics: "C#, .NET, ASP.NET, MVC", preview: "/assets/certificates/mcsa-web-applications-preview.jpg", document: "/assets/certificates/mcsa-web-applications.pdf" },
  { title: "Web Design", provider: "Tehran Institute of Technology", issued: "Apr 2019", duration: "80h", topics: "HTML, CSS, JavaScript, jQuery" },
];

export const skillGroups = [
  { title: "Languages", skills: ["C#", "SQL", "Python", "Go (foundational)", "JavaScript (foundational)", "Bash scripting"] },
  { title: "Architecture & Design", skills: ["Software engineering", "system design", "software architecture", "distributed systems", "microservices", "event-driven architecture", "DDD", "CQRS", "event sourcing", "clean architecture", "modular monolith", "SOA", "SOLID", "OOP", "design patterns"] },
  { title: "Backend & Communication", skills: [".NET", "ASP.NET Core", "Entity Framework", "FastAPI", "REST APIs", "gRPC", "SignalR", "RabbitMQ", "YARP", "Ocelot", "MVC", "WCF", "GraphQL", "Quartz", "asynchronous programming", "concurrency"] },
  { title: "Databases & Search", skills: ["SQL Server", "PostgreSQL", "MongoDB", "Redis", "Elasticsearch"] },
  { title: "AI & Automation", skills: ["Large Language Models (LLMs)", "AI agents", "AI automation", "agentic workflows", "AI agent skills", "RAG", "LangChain", "LangGraph", "Qdrant", "hybrid retrieval", "BM25", "reranking", "RAG evaluation", "MCP", "Ollama", "Claude Code", "Cursor", "Codex"] },
  { title: "Observability & Reliability", skills: ["OpenTelemetry", "ELK Stack", "Grafana", "Prometheus", "Seq", "distributed tracing", "health checks", "performance optimization"] },
  { title: "DevOps & Testing", skills: ["Git", "CI/CD (continuous integration and continuous delivery)", "Linux", "Docker", "Kubernetes", "xUnit", "unit testing", "architectural testing", "TDD"] },
  { title: "Web", skills: ["HTML", "CSS", "JavaScript"] },
];

export const languages = [
  { name: "English", proficiency: "Professional" },
  { name: "French (Français)", proficiency: "Basic" },
];
